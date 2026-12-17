// Copyright 2026 TypeFox GmbH
// This program and the accompanying materials are made available under the
// terms of the MIT License, which is available in the project root.

package fastbelt

import (
	"slices"
	"testing"
)

func TestNodeTokensFindKeyword(t *testing.T) {
	keywordState := NewTokenType(1, "state", "state", TokenKindKeyword, nil, []rune{'s'})
	keywordComma := NewTokenType(2, ",", ",", TokenKindKeyword, nil, []rune{','})
	tokenID := NewTokenType(3, "ID", "ID", TokenKindToken, nil, nil)

	stateToken := &Token{Type: keywordState, Image: "state"}
	nameToken := &Token{Type: tokenID, Image: "state"} // an identifier which looks like the keyword
	comma1 := &Token{Type: keywordComma, Image: ","}
	comma2 := &Token{Type: keywordComma, Image: ","}
	synthetic := NewSyntheticToken("state", nil) // has no token type

	tokens := NodeTokens{stateToken, nameToken, comma1, synthetic, comma2}

	cases := []struct {
		name     string
		tokens   NodeTokens
		keyword  string
		wantOne  *Token
		wantMany []*Token
	}{
		{"single match", tokens, "state", stateToken, []*Token{stateToken}},
		{"first of multiple matches", tokens, ",", comma1, []*Token{comma1, comma2}},
		{"unknown keyword", tokens, "end", nil, nil},
		{"empty keyword", tokens, "", nil, nil},
		{"empty tokens", NodeTokens{}, "state", nil, nil},
		{"nil tokens", nil, "state", nil, nil},
		{"nil token in list", NodeTokens{nil, stateToken}, "state", stateToken, []*Token{stateToken}},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := c.tokens.FindKeyword(c.keyword); got != c.wantOne {
				t.Errorf("FindKeyword(%q) = %v, want %v", c.keyword, got, c.wantOne)
			}

			got := slices.Collect(c.tokens.FindKeywords(c.keyword))
			if len(got) != len(c.wantMany) {
				t.Fatalf("FindKeywords(%q) returned %d tokens, want %d", c.keyword, len(got), len(c.wantMany))
			}
			for i := range got {
				if got[i] != c.wantMany[i] {
					t.Errorf("FindKeywords(%q)[%d] = %v, want %v", c.keyword, i, got[i], c.wantMany[i])
				}
			}
		})
	}
}

func TestNodeTokensFindKind(t *testing.T) {
	const (
		kindA = 10
		kindB = 11
		kindC = 12
	)
	a1 := &Token{Image: "a1", Kind: kindA}
	b := &Token{Image: "b", Kind: kindB}
	a2 := &Token{Image: "a2", Kind: kindA}
	synthetic := NewSyntheticToken("a1", nil) // has kind -1

	tokens := NodeTokens{a1, b, nil, synthetic, a2}

	cases := []struct {
		name     string
		tokens   NodeTokens
		kinds    []int
		wantOne  *Token // expected result of FindKind(kinds[0])
		wantMany []*Token
	}{
		{"single match", tokens, []int{kindB}, b, []*Token{b}},
		{"first of multiple matches", tokens, []int{kindA}, a1, []*Token{a1, a2}},
		{"several kinds keep token order", tokens, []int{kindB, kindA}, b, []*Token{a1, b, a2}},
		{"unknown kind", tokens, []int{kindC}, nil, nil},
		{"synthetic kind", tokens, []int{-1}, synthetic, []*Token{synthetic}},
		{"no kinds", tokens, nil, nil, nil},
		{"empty tokens", NodeTokens{}, []int{kindA}, nil, nil},
		{"nil tokens", nil, []int{kindA}, nil, nil},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if len(c.kinds) > 0 {
				if got := c.tokens.FindKind(c.kinds[0]); got != c.wantOne {
					t.Errorf("FindKind(%d) = %v, want %v", c.kinds[0], got, c.wantOne)
				}
			}
			got := slices.Collect(c.tokens.FindKinds(c.kinds...))
			if !slices.Equal(got, c.wantMany) {
				t.Errorf("FindKinds(%v) = %v, want %v", c.kinds, got, c.wantMany)
			}
		})
	}
}

func TestNodeTokensFindLast(t *testing.T) {
	keywordComma := NewTokenType(1, ",", ",", TokenKindKeyword, nil, []rune{','})
	tokenID := NewTokenType(2, "ID", "ID", TokenKindToken, nil, nil)
	const (
		kindComma = 10
		kindName  = 11
	)
	a := &Token{Type: tokenID, Image: "a", Kind: kindName}
	comma1 := &Token{Type: keywordComma, Image: ",", Kind: kindComma}
	b := &Token{Type: tokenID, Image: "b", Kind: kindName}
	comma2 := &Token{Type: keywordComma, Image: ",", Kind: kindComma}
	synthetic := NewSyntheticToken(",", nil) // has no token type and kind -1

	tokens := NodeTokens{a, comma1, b, comma2, nil, synthetic}

	cases := []struct {
		name        string
		tokens      NodeTokens
		wantKeyword *Token // expected result of FindLastKeyword(",")
		wantKind    *Token // expected result of FindLastKind(kindName)
	}{
		{"last of multiple matches", tokens, comma2, b},
		{"single match", tokens[:2], comma1, a},
		{"no match", NodeTokens{synthetic}, nil, nil},
		{"empty tokens", NodeTokens{}, nil, nil},
		{"nil tokens", nil, nil, nil},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := c.tokens.FindLastKeyword(","); got != c.wantKeyword {
				t.Errorf("FindLastKeyword(\",\") = %v, want %v", got, c.wantKeyword)
			}
			if got := c.tokens.FindLastKind(kindName); got != c.wantKind {
				t.Errorf("FindLastKind(%d) = %v, want %v", kindName, got, c.wantKind)
			}
		})
	}
}

func TestNodeTokensFindType(t *testing.T) {
	tokenID := NewTokenType(1, "ID", "ID", TokenKindToken, nil, nil)
	tokenString := NewTokenType(2, "STRING", "STRING", TokenKindToken, nil, nil)
	tokenNumber := NewTokenType(3, "NUMBER", "NUMBER", TokenKindToken, nil, nil)
	literal := NewTokenGroup(4, "Literal", "Literal", []*TokenType{tokenString, tokenNumber})

	number := &Token{Type: tokenNumber, Image: "1"}
	id1 := &Token{Type: tokenID, Image: "a"}
	str := &Token{Type: tokenString, Image: "'a'"}
	id2 := &Token{Type: tokenID, Image: "b"}
	synthetic := NewSyntheticToken("a", nil) // has no token type

	tokens := NodeTokens{synthetic, number, nil, id1, str, id2}

	cases := []struct {
		name     string
		tokens   NodeTokens
		types    []*TokenType
		wantOne  *Token // expected result of FindType(types[0])
		wantMany []*Token
	}{
		{"single match", tokens, []*TokenType{tokenString}, str, []*Token{str}},
		{"first of multiple matches", tokens, []*TokenType{tokenID}, id1, []*Token{id1, id2}},
		{"token group", tokens, []*TokenType{literal}, number, []*Token{number, str}},
		{"several types keep token order", tokens, []*TokenType{tokenID, tokenNumber}, id1, []*Token{number, id1, id2}},
		{"overlapping types yield a token once", tokens, []*TokenType{tokenString, literal}, str, []*Token{number, str}},
		{"no match", NodeTokens{id1}, []*TokenType{tokenString}, nil, nil},
		{"nil type", tokens, []*TokenType{nil}, nil, nil},
		{"no types", tokens, nil, nil, nil},
		{"nil tokens", nil, []*TokenType{tokenID}, nil, nil},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if len(c.types) > 0 {
				if got := c.tokens.FindType(c.types[0]); got != c.wantOne {
					t.Errorf("FindType() = %v, want %v", got, c.wantOne)
				}
			}
			if got := slices.Collect(c.tokens.FindTypes(c.types...)); !slices.Equal(got, c.wantMany) {
				t.Errorf("FindTypes() = %v, want %v", got, c.wantMany)
			}
		})
	}

	for token := range tokens.FindTypes(tokenID) {
		if token != id1 {
			t.Errorf("FindTypes() continued with %v after the loop ended", token)
		}
		break
	}
}

func TestNodeTokensBeforeAfter(t *testing.T) {
	// "a, b" at offset 2
	a := &Token{Image: "a", Range: NewTextRange(2, 3)}
	comma := &Token{Image: ",", Range: NewTextRange(3, 4)}
	b := &Token{Image: "b", Range: NewTextRange(5, 6)}
	tokens := NodeTokens{a, comma, b}

	cases := []struct {
		name       string
		tokens     NodeTokens
		offset     int32
		wantBefore NodeTokens
		wantAfter  NodeTokens
	}{
		{"in front of all tokens", tokens, 0, nil, tokens},
		{"start of the first token", tokens, 2, nil, tokens},
		{"between adjacent tokens", tokens, 3, NodeTokens{a}, NodeTokens{comma, b}},
		{"in the gap between tokens", tokens, 4, NodeTokens{a, comma}, NodeTokens{b}},
		{"end of the last token", tokens, 6, tokens, nil},
		{"nil tokens", nil, 3, nil, nil},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := c.tokens.Before(c.offset); !slices.Equal(got, c.wantBefore) {
				t.Errorf("Before(%d) = %v, want %v", c.offset, got, c.wantBefore)
			}
			if got := c.tokens.After(c.offset); !slices.Equal(got, c.wantAfter) {
				t.Errorf("After(%d) = %v, want %v", c.offset, got, c.wantAfter)
			}
		})
	}

	t.Run("token around the offset", func(t *testing.T) {
		word := NodeTokens{{Image: "word", Range: NewTextRange(0, 4)}}
		if got := word.Before(2); len(got) != 0 {
			t.Errorf("Before(2) = %v, want no tokens", got)
		}
		if got := word.After(2); len(got) != 0 {
			t.Errorf("After(2) = %v, want no tokens", got)
		}
	})

	t.Run("appending does not change the node's tokens", func(t *testing.T) {
		_ = append(tokens.Before(3), b)
		if tokens[1] != comma {
			t.Errorf("tokens[1] = %v, want the comma", tokens[1])
		}
	})
}

func TestAstNodeBaseTokens(t *testing.T) {
	var nilNode *AstNodeBase
	if got := nilNode.Tokens().FindKeyword("state"); got != nil {
		t.Errorf("FindKeyword on nil node = %v, want nil", got)
	}

	keyword := NewTokenType(1, "state", "state", TokenKindKeyword, nil, []rune{'s'})
	node := &AstNodeBase{}
	AssignToken(node, &Token{Type: keyword, Image: "state"}, 0)
	if got := node.Tokens().FindKeyword("state"); got == nil || got.Image != "state" {
		t.Errorf("FindKeyword on node with token = %v, want the state token", got)
	}
}
