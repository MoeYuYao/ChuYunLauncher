package http

import (
	"net/http"
	"net/url"
	"strings"
)



type HttpRequestClient struct{
	Client *http.Client
}

type HttpRequestHandler struct {
	Proxied http.Transport
}


type HttpRequestError struct {

}


var transport = &http.Transport{}

// ====== HTTP Client ======

// Common request
var RequestClient = &http.Client{
	
}

// CurseForge Client with application api key
var CurseForgeApiClient = &http.Client{}


func StartHttpServer(){

}

func AcceptRequestContext(){

}

func adaptProxyChange(){

}

func (c *HttpRequestClient) GetData(url string) (result []byte, err error){

}

func (c *HttpRequestClient) GetString(url string) (result string, err error){

}


func (c *HttpRequestClient) GetStream(url string) (result string, err error){

}


func (c *HttpRequestClient) PostData(){
	
}

func (c *HttpRequestClient) PostString(){

}

func (c *HttpRequestClient) DeleteData(){

}

func (c *HttpRequestClient) PutData(){

}

