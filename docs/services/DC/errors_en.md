# DC (DC) Error Codes

This file is the model error code table for all operations of the service DC. The "Common Error Codes" section of each operation document references this file.

| Error Code | HTTP Status | Description | Solution |
| --- | --- | --- | --- |
| DC.0000 | 400 | The request body is abnormal. | Correct the parameter settings and send the request again. |
| DC.0001 | 400 | Request parameter error. | Correct the parameter settings and send the request again. |
| DC.0002 | 400 | The resource to be operated or queried does not exist. | Correct the parameter settings and send the request again. |
| DC.0003 | 400 | System error. | Correct the parameter settings and send the request again. |
| DC.0004 | 400 | The IP address is invalid. | Correct the parameter settings and send the request again. |
| DC.0005 | 400 | Failed to call the VPC API. | Correct the parameter settings and send the request again. |
| DC.0006 | 400 | Failed to call the MO API. | Correct the parameter settings and send the request again. |
| DC.0007 | 400 | The VPC does not exist. | Correct the parameter settings and send the request again. |
| DC.0008 | 400 | The BGP ASN is out of range. | Correct the parameter settings and send the request again. |
| DC.0009 | 400 | Invalid policy. | Contact technical support. |
| DC.0010 | 400 | The VPC_VNI does not exist. | Contact technical support. |
| DC.0011 | 400 | The AGENT is abnormal. | Correct the parameter settings and send the request again. |
| DC.0012 | 400 | Failed to call the CBC API. | Contact technical support. |
| DC.0013 | 400 | You have no permission to operate the field. | Contact technical support. |
| DC.1000 | 400 | Insufficient connection bandwidth. | Contact technical support. |
| DC.1001 | 400 | A VLAN is specified for a non-hosted connection. | Contact technical support. |
| DC.1002 | 400 | Failed to create a hosted connection. | Contact technical support. |
| DC.1003 | 400 | A VLAN is not specified for a hosted connection. | Contact technical support. |
| DC.1004 | 400 | A non-operations connection is selected for creating a hosted connection. | Contact technical support. |
| DC.1005 | 400 | The connection is abnormal. | Contact technical support. |
| DC.1006 | 400 | The device and type cannot be modified when the connection is in use. | Contact technical support. |
| DC.1007 | 400 | The connection is in use. | Contact technical support. |
| DC.1008 | 400 | Hosted connection VLANs conflict. | Contact technical support. |
| DC.1010 | 400 | Connection bandwidth is decreased. | Contact technical support. |
| DC.1011 | 400 | Connection bandwidth cannot be modified. | Contact technical support. |
| DC.1012 | 400 | The connection does not exist. | Contact technical support. |
| DC.1014 | 400 | A redundant connection is set for a non-standard connection. | Contact technical support. |
| DC.1015 | 400 | The connection or LAG does not exist. | Contact technical support. |
| DC.1017 | 400 | The VLAN ID of the hosted connection is 0. | Contact technical support. |
| DC.1019 | 400 | The connection quota has been used up. | Contact technical support. |
| DC.1100 | 400 | The local endpoint group ID of the virtual gateway is invalid. | Contact technical support. |
| DC.1101 | 400 | The number of local subnets exceeds the limit. | Contact technical support. |
| DC.1102 | 400 | The standby device is specified when the active device is not specified. | Contact technical support. |
| DC.1103 | 400 | The active and standby devices are the same. | Contact technical support. |
| DC.1104 | 400 | The device information cannot be updated for the virtual gateway. | Contact technical support. |
| DC.1105 | 400 | The local CIDR block overlap with the remote CIDR block. | Contact technical support. |
| DC.1106 | 400 | The virtual gateway is in use. | Contact technical support. |
| DC.1107 | 400 | Virtual gateway VLANs are exhausted. | Contact technical support. |
| DC.1108 | 400 | Virtual gateway VNIs are exhausted. | Contact technical support. |
| DC.1109 | 400 | Virtual gateway VRFs are exhausted. | Contact technical support. |
| DC.1110 | 400 | A virtual gateway has been associated with the VPC. | Contact technical support. |
| DC.1111 | 400 | This virtual gateway does not exist. | Contact technical support. |
| DC.1112 | 400 | The devices used the virtual gateway are not in active/standby mode. | Contact technical support. |
| DC.1113 | 400 | The virtual gateway is in the cutover state. | Contact technical support. |
| DC.1114 | 400 | traffic_mode cannot be updated for VLANs or virtual gateways with a single VTEP device. | Contact technical support. |
| DC.1115 | 400 | The VNI of the virtual gateway does not exist. | Contact technical support. |
| DC.1116 | 400 | Failed to update the route gateway. | Contact technical support. |
| DC.1117 | 400 | The virtual gateway has been associated with two connections and cannot be associated with more connections. | Contact technical support. |
| DC.1118 | 400 | The virtual gateway is being operated (locked). | Contact technical support. |
| DC.1119 | 400 | Failed to create the route gateway device group. | Contact technical support. |
| DC.1120 | 400 | The main_az_list configuration item is incorrect. | Contact technical support. |
| DC.1200 | 400 | No LAG or connection is specified for the virtual interface. | Contact technical support. |
| DC.1201 | 400 | The connection does not match the virtual gateway type. | Contact technical support. |
| DC.1202 | 400 | Virtual interfaces of the double ipsec type cannot be created. | Contact technical support. |
| DC.1203 | 400 | No ASN is specified for a BGP virtual interface. | Contact technical support. |
| DC.1204 | 400 | Creating virtual interfaces is not supported for operations connections. | Contact technical support. |
| DC.1205 | 400 | The status of the resource associated with the virtual interface is abnormal. | Contact technical support. |
| DC.1206 | 400 | The hosted connection has been associated with a virtual interface. | Contact technical support. |
| DC.1207 | 400 | The VLAN of the virtual interface is inconsistent with that of the hosted connection. | Contact technical support. |
| DC.1208 | 400 | The bandwidth of the virtual interface associated with a hosted connection cannot be modified. | Contact technical support. |
| DC.1209 | 400 | Virtual interface VLANs conflict. | Contact technical support. |
| DC.1210 | 400 | The virtual interface status cannot be changed. | Contact technical support. |
| DC.1211 | 400 | This virtual interface does not exist. | Contact technical support. |
| DC.1212 | 400 | The virtual gateway is in a different group from the connection. | Contact technical support. |
| DC.1213 | 400 | The virtual interface does not match the tenant. | Contact technical support. |
| DC.1214 | 400 | The virtual interface has been used. | Contact technical support. |
| DC.1215 | 400 | The virtual interface type does not match. | Contact technical support. |
| DC.1216 | 400 | The local gateway to be associated or disassociated is invalid. | Contact technical support. |
| DC.1217 | 400 | The IES ID of the connection does not match that of the local gateway. | Contact technical support. |
| DC.1218 | 400 | The local gateway does not match. | Contact technical support. |
| DC.1219 | 400 | A virtual interface with VLAN 0 is created. | Contact technical support. |
| DC.1220 | 400 | The public vif email field is empty. | Contact technical support. |
| DC.1221 | 400 | The selected virtual gateway device does not support access from Direct Connect locations. | Contact technical support. |
| DC.1222 | 400 | Insufficient POP VNI. | Contact technical support. |
| DC.1223 | 400 | The local BGP ASN is the same as the remote BGP ASN. | Contact technical support. |
| DC.1224 | 400 | The virtual interface of the connection terminated at a Direct Connect location does not support VLAN 0. | Contact technical support. |
| DC.1225 | 400 | The number of virtual interfaces for which traffic statistics collection is enabled exceeds the limit. | Contact technical support. |
| DC.1226 | 400 | Traffic statistics collection cannot be enabled on Layer 2 remote interfaces that have no sub-interfaces. | Contact technical support. |
| DC.1227 | 400 | Traffic statistics cannot be updated because the VIF is abnormal. | Contact technical support. |
| DC.1400 | 400 | The number of endpoint groups exceeds the limit. | Contact technical support. |
| DC.1401 | 400 | Duplicate CIDR blocks. | Contact technical support. |
| DC.1402 | 400 | The endpoint group is in use. | Contact technical support. |
| DC.1403 | 400 | The endpoint group does not exist. | Contact technical support. |

