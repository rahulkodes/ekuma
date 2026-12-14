// SPDX-License-Identifier: 0BSD
// SPDX-FileCopyrightText: 2026 Hajime Hoshi

package ekuma_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/hajimehoshi/ekuma"
)

func TestSymbolPropertyOperations(t *testing.T) {
	ctx := t.Context()
	var vm ekuma.VM
	sym, err := runScript(ctx, &vm, "sym.js", `Symbol("desc")`)
	if err != nil {
		t.Fatal(err)
	}

	got, err := sym.Get(ctx, "description")
	if err != nil {
		t.Fatalf("sym.Get(description): %v", err)
	}
	if got.String() != "desc" {
		t.Errorf("sym.Get(description) = %q, want %q", got.String(), "desc")
	}

	empty, err := runScript(ctx, &vm, "empty.js", `Symbol()`)
	if err != nil {
		t.Fatal(err)
	}
	got, err = empty.Get(ctx, "description")
	if err != nil {
		t.Fatalf("Symbol().Get(description): %v", err)
	}
	if !got.IsUndefined() {
		t.Errorf("Symbol().Get(description) = %s, want undefined", got.String())
	}

	got, err = sym.Call(ctx, "toString")
	if err != nil {
		t.Fatalf("sym.Call(toString): %v", err)
	}
	if got.String() != "Symbol(desc)" {
		t.Errorf("sym.Call(toString) = %q, want %q", got.String(), "Symbol(desc)")
	}

	err = sym.Set(ctx, "x", 1)
	se, ok := errors.AsType[*ekuma.ScriptError](err)
	if !ok {
		t.Errorf("sym.Set(x, 1) err = %T(%v), want *ekuma.ScriptError", err, err)
	} else if !isInstance(t, &vm, se.Value, "TypeError") {
		t.Errorf("sym.Set(x, 1) thrown value = %v, want TypeError", se.Value)
	}

	obj, err := runScript(ctx, &vm, "obj.js", `({})`)
	if err != nil {
		t.Fatal(err)
	}
	_, err = obj.InstanceOf(ctx, sym)
	se, ok = errors.AsType[*ekuma.ScriptError](err)
	if !ok {
		t.Errorf("obj.InstanceOf(sym) err = %T(%v), want *ekuma.ScriptError", err, err)
	} else if !isInstance(t, &vm, se.Value, "TypeError") {
		t.Errorf("obj.InstanceOf(sym) thrown value = %v, want TypeError", se.Value)
	}

	if got := sym.String(); got != "<symbol>" {
		t.Errorf("sym.String() = %q, want %q", got, "<symbol>")
	}

	func() {
		defer func() {
			p := recover()
			s, ok := p.(string)
			if !ok || !strings.HasPrefix(s, "ekuma: value belongs to another VM") {
				t.Errorf("foreign ValueOf(sym) panic = %T(%v), want string with prefix %q", p, p, "ekuma: value belongs to another VM")
			}
		}()
		var other ekuma.VM
		other.ValueOf(sym)
		t.Error("foreign ValueOf(sym) did not panic")
	}()
}
