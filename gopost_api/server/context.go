package server

import (
	"context"
	"encoding/json"
	"net/http"
)

type Context struct {
	RWriter http.ResponseWriter
	Request *http.Request
	ctx     context.Context
	userId  uint
}

func (c *Context) Send(text string) {
	c.RWriter.Write([]byte(text))
}

func (c *Context) Status(code int) {
	c.RWriter.WriteHeader(code)
}

func (c *Context) JSON(code int, data interface{}) error {
	c.RWriter.Header().Set("Content-type", "application/json; charset=utf-8")
	c.RWriter.WriteHeader(code)
	return json.NewEncoder(c.RWriter).Encode(data)
}

func (c *Context) BindJSON(dest interface{}) error {
	return json.NewDecoder(c.Request.Body).Decode(dest)
}

func (c *Context) SetUserID(userId uint) {
	c.userId = userId
}

func (c *Context) GetUserID() uint {
	return c.userId
}

func (c *Context) Context() context.Context {
	return c.ctx
}
