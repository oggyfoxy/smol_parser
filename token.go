package github.com/oggyfoxy/smol_parser

import (
  "io"
  "bytes"
	"bufio"
  "error"
)

//TODO: implement token types and states for a minimal tokenizer
// will also assume character encoding is UTF-8


type TokenType byte

const (
  Doctype TokenType = iota // iota increments in const (i.e. Doctype = 1, Characters = 2)
  Characters
  SpaceCharacters
  StartTag
  EndTag
  EmptyTag
  Comment
  TokenError
)

type Attribute struct {
  Key, Value []byte
}

type Token struct {
  Type TokenType 
  Attr []Attribute // only for start and end tag tokens (StartTag / EndTag)
  Data []byte
  SelfClosing bool // must be unset if start or end
}


type state uint8

const (
  stData state = iota
  TagOpen
  TagName
  EndTagOpen
  BeforeAttrName
  AttrName
  BeforeAttrValue
  AttrValueDQ
  AttrValueSQ
  AttrValueUQ
  SelfClosing
  MarkupDeclOpen
  Rawtext
  Rcdata
  CharRef
)


// TODO: figure out what i gotta add to the tokenizer struct for a mvp 
type Tokenizer struct { 
  r *bufio.Reader // buffered input  
  i, start int
  tok Token
  attrs []Attribute   
  err error
  buf []byte
  maxBuf int // 0 is max buffer size 
  st state
}


// TODO: states to implement: data, RCDATA, RAWTEXT, script, tag open, end tag open, tagname, attrname, BeforeAttrValue, AttrValue{DQ,SQ,U}, SelfClosingStartTag, Comment, CharRe


// will implement a switch based state logic

func (z *Tokenizer) Next() (Token, error) {
  if z.err != nil {
    return Token{Type: TokenError}, t.err
  }

   
  switch z.st {
    case stData:
      if z.buf[i] == '&' {
        
      }
     

  }
  
}









