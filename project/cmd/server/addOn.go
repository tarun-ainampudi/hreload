package main

import (
	"strings"
)

func handleName(name string) string {
	if len(name) > 15{
		if strings.Contains(name," "){
			return strings.Split(name," ")[0]
		}
		if strings.Contains(name,"-"){
			return strings.Split(name,"-")[0]
		}
		if strings.Contains(name,"_"){
			return strings.Split(name,"_")[0]
		}
		if strings.Contains(name,"."){
			return strings.Split(name,".")[0]
		}
		return name[:15]
	}else{
		return name
	}
}