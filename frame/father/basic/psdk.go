package basic

import (
	"github.com/prtmax/psdk-go/frame/device/adapter/basic"
	adapterTypes "github.com/prtmax/psdk-go/frame/device/adapter/types"
	"github.com/prtmax/psdk-go/frame/father/args"
	"github.com/prtmax/psdk-go/frame/father/command"
)

type PSDK[T any] interface {
	/*
	   Current sdk version
	*/
	version() string

	/*
	   The author for sdk
	*/
	author() string

	/**
	  Set variable
	*/
	variable(name string, value string) T

	/**
	  Raw command
	*/
	raw(raw args.Raw) T

	/**
	  Get commander
	*/
	commander() command.Commander

	/**
	  Get command
	*/
	command() command.Command

	/**
	  Get connected device
	*/
	connectedDevice() basic.ConnectedDevice

	/**
	  Write data
	*/
	write(bytes []byte) adapterTypes.WriteReporter

	/**
	  Read data
	*/
	read() []byte

	/**
	  Clear
	*/
	clear()
}
