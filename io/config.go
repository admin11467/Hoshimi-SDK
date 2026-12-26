package io

import (
	"errors"

	Hoshimi "github.com/admin11467/Hoshimi-SDK"
)

func GetConfig(label string) (any,error){
	value := Hoshimi.Config.Config[label]
	if value == "" {
		return nil,errors.New("No Config") 
	}
	return value,nil
}

func GetAllConfig()(any){
	return Hoshimi.Config.Config
}