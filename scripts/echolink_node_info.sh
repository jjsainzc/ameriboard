#!/bin/sh

buscar_nodo_echolink() {
    query="$1"
    if [ -z "$query" ]; then
        echo "Uso: $0 <indicativo_o_nodo>" >&2
        return 1
    fi

    url="https://www.echolink.org/validation/node_lookup.jsp"

    # 1. Descargar la página inicial para detectar dinámicamente el 'name' del <input type="text">
    param_name=$(curl -s -L -A "Mozilla/5.0" "$url" | \
        tr '\n\r' ' ' | \
        grep -oiE '<input[^>]*type=["'\'']?text["'\'']?[^>]*>' | \
        head -n 1 | \
        sed -nE 's/.*name=["'\'']?([^"'\'' >]+).*/\1/ip')

    # Si por alguna razón no lo detecta, usa 'sel' como respaldo
    [ -z "$param_name" ] && param_name="sel"

    # 2. Enviar la búsqueda por POST con el nombre de campo exacto
    curl -s -L -X POST \
         -A "Mozilla/5.0" \
         --data-urlencode "${param_name}=${query}" \
         "$url" | \
    tr '\n\r' ' ' | \
    sed 's/<\/tr>/<\/tr>\n/gi' | \
    awk '
    BEGIN {
        print "["
        first = 1
    }
    /<td/ {
        # Extraer el contenido de cada celda <td>
        line = $0
        # Reemplazar </td> por un separador único (|) y limpiar etiquetas HTML
        gsub(/<\/td>/, "|", line)
        gsub(/<[^>]*>/, "", line)
        gsub(/ /, " ", line)
        
        n = split(line, cols, "|")
        if (n >= 2) {
            gsub(/^[ \t]+|[ \t]+$/, "", cols[1])
            gsub(/^[ \t]+|[ \t]+$/, "", cols[2])
            
            if (cols[1] != "" && cols[2] != "") {
                if (!first) print ","
                if (cols[2] ~ /^[0-9]+$/) {
                    printf "  {\"callsign\": \"%s\", \"node_number\": %s}", cols[1], cols[2]
                } else {
                    printf "  {\"callsign\": \"%s\", \"node_number\": \"%s\"}", cols[1], cols[2]
                }
                first = 0
            }
        }
    }
    END {
        print "\n]"
    }'
}

buscar_nodo_echolink "$1"

