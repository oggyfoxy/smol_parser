package github.com/oggyfoxy/smol_parser

import (
  "io"
	"bufio"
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
  EOFToken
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
  // stop if theres an error
  if z.err != nil {
    return Token{Type: TokenError}, t.err
  }

  // read one byte at a time from bufio.Reader (r)
  b, err = z.r.ReadByte() 
  if err != nil {
    if err == io.EOF {
      return Token{Type: EOFToken}, nil
    }
  }

  if err == io.EOF {
    if len(z.buf > 0) {
      t:= Token{EOFToken, z.buf}
      z.buf = nil
      return t, nil
    }
    return Token{EOFToken, nil}, nil

  }
  
  switch z.st {
		
		// data
    case stData:
        switch b {
          case '<':
            if len(z.buf > 0) {
              t:= Token{Characters, z.buf}
              z.buf = nil
              z.st = TagOpen
              z.r.UnreadByte()
              return t, nil
            }
            z.st = TagOpen 
            return z.Next()
          case '&':
            z.st = CharRef
						z.buf = append(z.buf, '&')
						return z.Next()

          default:
            z.buf = append(z.buf, b)
            return z.Next()
        }    
      
     
		// < 
    case TagOpen: 
      switch b {
        case '!':
          z.st = MarkDeclOpen
          return Token{Type: Characters, Data: z.buf}, nil
      	case '/':
        	z.st = EndTagOpen
        	return Token{Type: EndTagToken, Data: []byte("</")}, nil
      	default:
       	 z.buf = append(z.buf, b)
       	 z.st = TagName
     	}
			return z.Next()


		// </tag
		case EndTagOpen:
			if b = '>' {
				t:= Token{EndTagToken, z.buf}
				z.buf = nil
				z.st = stData
				return t, nil
			}
			z.buf = append(z.buf, nil)
			return z.Next()



		case TagName:
			if b = '>' {
				t:= Token{EndTagToken, z.buf}
				z.buf = nil
				z.st = stData
				return t, nil
			}
			z.buf = append(z.buf, nil)
			return z.Next()

		
		case AttrName:
			switch b {
				case '=':
				case ' ':
				case '>'
				case '/'
			}

		case BeforeAttrValue:

  }

	return Token{}, nil
}











