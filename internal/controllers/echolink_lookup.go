package controllers

// Paquete que maneja la búsqueda de nodos EchoLink y la consulta de respaldo.
// Permite realizar búsquedas locales y de respaldo, así como procesar los resultados de la búsqueda.

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"golang.org/x/net/html"
)

// EchoLink constants.
const (
	echoLinkLookupURL      = "https://www.echolink.org/validation/node_lookup.jsp"
	echoLinkLookupTimeout  = 3 * time.Second
	echoLinkLookupMaxBytes = 2 << 20
)

// echoLinkCallsignType devuelve el tipo de llamada EchoLink basado en el sufijo o prefijo.
// Los tipos posibles son: "REPEATER", "LINK", "CONFERENCE" y "USER".
func echoLinkCallsignType(call string) string {
	switch {
	case strings.HasSuffix(call, "-R"):
		return "REPEATER"
	case strings.HasSuffix(call, "-L"):
		return "LINK"
	case strings.HasPrefix(call, "*") && strings.HasSuffix(call, "*"):
		return "CONFERENCE"
	default:
		return "USER"
	}
}

// searchWithFallback realiza una búsqueda de nodo EchoLink utilizando primero el directorio local y, si no se encuentra, realiza una consulta de respaldo.
// Devuelve el resultado de la búsqueda y un error si ocurre algún problema.
func (d *echoLinkNodeDirectory) searchWithFallback(ctx context.Context, query string) (echoLinkNodeSearchResult, error) {
	result, err := d.search(query)
	if err != nil && !errors.Is(err, errEchoLinkDirectoryUnavailable) {
		return result, err
	}
	if err == nil && len(result.Entries) != 0 {
		return result, nil
	}

	client := d.lookupClient
	if client == nil {
		client = http.DefaultClient
	}
	address := d.lookupURL
	if address == "" {
		address = echoLinkLookupURL
	}
	ctx, cancel := context.WithTimeout(ctx, echoLinkLookupTimeout)
	defer cancel()
	result, err = lookupEchoLinkNode(ctx, client, address, strings.TrimSpace(query))
	if err != nil {
		log.Printf("EchoLink: falló la consulta de respaldo: %v", err)
		return echoLinkNodeSearchResult{}, fmt.Errorf("consulta de respaldo EchoLink: %w", err)
	}
	if len(result.Entries) > 0 {
		if err := d.merge(result.Entries, false); err != nil {
			log.Printf("EchoLink: falló el guardado de resultados de respaldo: %v", err)
			return echoLinkNodeSearchResult{}, fmt.Errorf("guardar resultados de respaldo EchoLink: %w", err)
		}
	}
	return result, nil
}

// lookupEchoLinkNode realiza una consulta de nodo EchoLink utilizando la URL y el cliente proporcionados.
// Devuelve el resultado de la búsqueda y un error si ocurre algún problema.
func lookupEchoLinkNode(ctx context.Context, client *http.Client, address, query string) (echoLinkNodeSearchResult, error) {
	get, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return echoLinkNodeSearchResult{}, err
	}
	page, err := echoLinkLookupPage(client, get)
	if err != nil {
		return echoLinkNodeSearchResult{}, err
	}
	form, err := html.Parse(strings.NewReader(page))
	if err != nil {
		return echoLinkNodeSearchResult{}, fmt.Errorf("procesar formulario: %w", err)
	}
	param := "sel"
	found := false
	walkEchoLinkHTML(form, func(n *html.Node) {
		if found || n.Type != html.ElementNode || n.Data != "input" {
			return
		}
		var kind, name string
		for _, attr := range n.Attr {
			switch attr.Key {
			case "type":
				kind = attr.Val
			case "name":
				name = attr.Val
			}
		}
		if strings.EqualFold(kind, "text") && name != "" {
			param, found = name, true
		}
	})
	values := url.Values{param: {query}}
	post, err := http.NewRequestWithContext(ctx, http.MethodPost, address, strings.NewReader(values.Encode()))
	if err != nil {
		return echoLinkNodeSearchResult{}, err
	}
	post.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	page, err = echoLinkLookupPage(client, post)
	if err != nil {
		return echoLinkNodeSearchResult{}, err
	}
	return parseEchoLinkLookup(page)
}

// echoLinkLookupPage maneja la solicitud HTTP a la página de búsqueda de EchoLink y lee la respuesta.
// Devuelve el contenido de la página como cadena y un error si ocurre algún problema.
func echoLinkLookupPage(client *http.Client, req *http.Request) (string, error) {
	req.Header.Set("User-Agent", "Mozilla/5.0")
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("solicitar página: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("solicitar página: HTTP %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, echoLinkLookupMaxBytes+1))
	if err != nil {
		return "", fmt.Errorf("leer página: %w", err)
	}
	if len(body) > echoLinkLookupMaxBytes {
		return "", errors.New("la respuesta supera el tamaño permitido")
	}
	return string(body), nil
}

// walkEchoLinkHTML recorre el árbol HTML y aplica la función de visita a cada nodo.
func walkEchoLinkHTML(n *html.Node, visit func(*html.Node)) {
	visit(n)
	for child := n.FirstChild; child != nil; child = child.NextSibling {
		walkEchoLinkHTML(child, visit)
	}
}

// echoLinkHTMLText extrae y devuelve el texto de un nodo HTML y sus descendientes.
// El texto se normaliza eliminando espacios en exceso.
func echoLinkHTMLText(n *html.Node) string {
	var text strings.Builder
	walkEchoLinkHTML(n, func(child *html.Node) {
		if child.Type == html.TextNode {
			text.WriteString(child.Data)
			text.WriteByte(' ')
		}
	})
	return strings.Join(strings.Fields(text.String()), " ")
}

// parseEchoLinkLookup procesa la página de resultados de búsqueda de EchoLink y extrae los datos relevantes.
// Devuelve una estructura echoLinkNodeSearchResult con los resultados y un error si ocurre algún problema.
func parseEchoLinkLookup(page string) (echoLinkNodeSearchResult, error) {
	doc, err := html.Parse(strings.NewReader(page))
	if err != nil {
		return echoLinkNodeSearchResult{}, fmt.Errorf("procesar resultados: %w", err)
	}
	result := echoLinkNodeSearchResult{Entries: make([]echoLinkDirectoryEntry, 0)}
	foundTable, noMatch, invalid := false, false, false
	walkEchoLinkHTML(doc, func(n *html.Node) {
		if n.Type != html.ElementNode {
			return
		}
		if n.Data == "p" && strings.Contains(strings.ToLower(echoLinkHTMLText(n)), "we found no match in our system for") {
			noMatch = true
		}
		if n.Data != "table" {
			return
		}
		validTable := false
		walkEchoLinkHTML(n, func(row *html.Node) {
			if row.Type != html.ElementNode || row.Data != "tr" {
				return
			}
			var headers, cells []string
			for cell := row.FirstChild; cell != nil; cell = cell.NextSibling {
				if cell.Type == html.ElementNode && cell.Data == "th" {
					headers = append(headers, echoLinkHTMLText(cell))
				} else if cell.Type == html.ElementNode && cell.Data == "td" {
					cells = append(cells, echoLinkHTMLText(cell))
				}
			}
			if len(headers) == 2 && strings.EqualFold(headers[0], "Callsign") && strings.EqualFold(headers[1], "Node Number") {
				validTable, foundTable = true, true
				return
			}
			if !validTable || len(cells) == 0 {
				return
			}
			if len(cells) != 2 {
				invalid = true
				return
			}
			call := normalizeEchoLinkCallsign(cells[0])
			node, nodeErr := strconv.Atoi(cells[1])
			digits := strings.Trim(cells[1], "0123456789") == ""
			if call == "" || !echoLinkTargetPattern.MatchString(call) || !digits || nodeErr != nil || node <= 0 || uint64(node) > 9007199254740991 {
				invalid = true
				return
			}
			if len(result.Entries) == echoLinkNodeSearchLimit {
				result.Truncated = true
				return
			}
			result.Entries = append(result.Entries, echoLinkDirectoryEntry{Node: node, Callsign: call, Type: echoLinkCallsignType(call)})
		})
	})
	if invalid || (foundTable && len(result.Entries) == 0) || (!foundTable && !noMatch) {
		return echoLinkNodeSearchResult{}, errors.New("respuesta de búsqueda EchoLink inválida")
	}
	return result, nil
}
