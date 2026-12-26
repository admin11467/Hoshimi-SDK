package io

import (
	"errors"

	Hoshimi "github.com/admin11467/Hoshimi-SDK"
)

func GetConfig(label string) (any,error){
	if v, ok := Hoshimi.Config.Config[label];ok{
		return v,nil
	}else{
		return nil,errors.New("No Config")
	}
}

func GetAllConfig()(any){
	return Hoshimi.Config.Config
}