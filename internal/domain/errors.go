package domain

import "errors"

var (
	// contract error and IPAM validation errors

	ErrInvalidConfig      = errors.New("invalid network configuration")
	ErrUnsupportedVersion = errors.New("unsupported CNI version")
	ErrInvalidContainerID = errors.New("invalid container ID")
	ErrInvalidNetNS       = errors.New("invalid network namespace path")
	ErrInvalidInterface   = errors.New("invalid network interface name")
	ErrCheckFailed        = errors.New("drift detected during CNI check")

	// IPAM errors
	ErrInvalidSubnet      = errors.New("invalid subnet")
	ErrInvalidAddress     = errors.New("invalid IP address")
	ErrAddressOutOfRange  = errors.New("IP address is out of range for the subnet")
	ErrAddressReserved    = errors.New("IP address is reserved and cannot be assigned")
	ErrPoolExhausted      = errors.New("IP address pool is exhausted")
	ErrLeaseNotFound      = errors.New("IP address lease not found")
	ErrLeaseAlreadyExists = errors.New(" IP address lease already exists")

	//Local Network errors and VXLAN overlay errors
	ErrInvalidMTU  = errors.New("invalid MTU")
	ErrInvalidVNI  = errors.New("invalid VNI VXLAN")
	ErrInvalidPort = errors.New("invalid UDP port")
	ErrInvalidMAC  = errors.New("invalid MAC address")
	ErrInvalidPeer = errors.New("VXLAN peer is invalid")
)
