package listenlive

/**
 * Este archivo contiene funciones para instalar y gestionar reglas de nftables:
 * para proteger el servicio Listen-live rechazando el tráfico UDP no deseado
 * dirigido a puertos específicos de la interfaz de bucle invertido.
 */

import (
	"encoding/binary"
	"errors"
	"fmt"
	"reflect"

	"github.com/google/nftables"
	"github.com/google/nftables/expr"
)

type nftGuard struct {
	table *nftables.Table
	chain *nftables.Chain
	rules []*nftables.Rule
}

func installNFTGuard(port int) (*nftGuard, error) {
	conn := &nftables.Conn{}
	table := conn.CreateTable(&nftables.Table{
		Family: nftables.TableFamilyIPv4,
		Name:   fmt.Sprintf("ameriboard_live_%d", port),
	})
	chain := conn.AddChain(&nftables.Chain{
		Table: table, Name: "prerouting",
		Type: nftables.ChainTypeFilter, Hooknum: nftables.ChainHookPrerouting,
		Priority: nftables.ChainPriorityRaw,
	})
	loopback := make([]byte, 16)
	copy(loopback, "lo")
	var expected [][]expr.Any
	for _, p := range []int{port, port + 1} {
		dest := make([]byte, 2)
		binary.BigEndian.PutUint16(dest, uint16(p))
		rule := &nftables.Rule{
			Table: table,
			Chain: chain,
			Exprs: []expr.Any{
				&expr.Meta{Key: expr.MetaKeyIIFNAME, Register: 1},
				&expr.Cmp{Op: expr.CmpOpNeq, Register: 1, Data: loopback},
				&expr.Meta{Key: expr.MetaKeyL4PROTO, Register: 1},
				&expr.Cmp{Op: expr.CmpOpEq, Register: 1, Data: []byte{17}},
				&expr.Payload{OperationType: expr.PayloadLoad, DestRegister: 1, Base: expr.PayloadBaseTransportHeader, Offset: 2, Len: 2},
				&expr.Cmp{Op: expr.CmpOpEq, Register: 1, Data: dest},
				&expr.Verdict{Kind: expr.VerdictDrop},
			},
		}
		expected = append(expected, rule.Exprs)
		conn.AddRule(rule)
	}
	if err := conn.Flush(); err != nil {
		return nil, fmt.Errorf("no se pudo instalar la protección nftables: %w", err)
	}
	guard := &nftGuard{table: table, chain: chain}
	rules, err := conn.GetRules(table, chain)
	if err != nil || len(rules) != 2 {
		return nil, fmt.Errorf("no se pudo verificar la protección nftables; se conserva la tabla %s: %v", table.Name, err)
	}
	for i := range rules {
		if !reflect.DeepEqual(rules[i].Exprs, expected[i]) {
			return nil, fmt.Errorf("regla nftables inesperada; se conserva la tabla %s", table.Name)
		}
	}
	guard.rules = rules
	if err := guard.check(); err != nil {
		return nil, fmt.Errorf("protección nftables no verificable; se conserva la tabla %s: %w", table.Name, err)
	}
	return guard, nil
}

func (g *nftGuard) check() error {
	conn := &nftables.Conn{}
	chain, err := conn.ListChain(g.table, g.chain.Name)
	if err != nil {
		return fmt.Errorf("consultar cadena nftables: %w", err)
	}
	if chain.Type != nftables.ChainTypeFilter || chain.Hooknum == nil || *chain.Hooknum != *nftables.ChainHookPrerouting ||
		chain.Priority == nil || *chain.Priority != *nftables.ChainPriorityRaw {
		return errors.New("la cadena nftables de protección fue modificada")
	}
	rules, err := conn.GetRules(g.table, g.chain)
	if err != nil {
		return fmt.Errorf("consultar reglas nftables: %w", err)
	}
	if len(rules) != len(g.rules) {
		return errors.New("las reglas nftables de protección fueron modificadas")
	}
	for i := range rules {
		if rules[i].Handle != g.rules[i].Handle || !reflect.DeepEqual(rules[i].Exprs, g.rules[i].Exprs) {
			return errors.New("las reglas nftables de protección fueron modificadas")
		}
	}
	return nil
}

func (g *nftGuard) remove() error {
	conn := &nftables.Conn{}
	conn.DelTable(g.table)
	if err := conn.Flush(); err != nil {
		return fmt.Errorf("retirar protección nftables: %w", err)
	}
	return nil
}
