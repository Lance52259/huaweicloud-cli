# CC (CC) Error Codes

This file is the model error code table for all operations of the service CC. The "Common Error Codes" section of each operation document references this file.

| Error Code | HTTP Status | Description | Solution |
| --- | --- | --- | --- |
| CC.1001 | 400 | Invalid parameters. | Enter valid parameters. |
| CC.1006 | 400 | A restricted account cannot operate APIs such as adding or modifying resources. | Contact customer service. |
| CC.1007 | 400 | Internal Server Error. | Contact customer service. |
| CC.1031 | 400 | The cloud connection name is already in use. | Change the cloud connection name. |
| CC.1032 | 400 | The cloud connection has network instances loaded. | Remove the network instances first. |
| CC.1033 | 400 | Insufficient cloud connection quota. | Contact customer service. |
| CC.1041 | 400 | Internal Server Error. | Contact customer service. |
| CC.1042 | 400 | The cloud connection is frozen. | Contact customer service. |
| CC.1043 | 400 | The cloud connection cannot be used to connect enterprise routers. | Contact customer service. |
| CC.1050 | 400 | The cross-border permit has not been approved. | Wait for the approval. |
| CC.1051 | 400 | No application for cross-border permit. | Please submit the cross-border application first. |
| CC.1052 | 400 | Inter-region bandwidths have been assigned from this bandwidth package. | Delete inter-region bandwidths first. |
| CC.1053 | 400 | The bandwidth package name is already in use. | Change the bandwidth package name. |
| CC.1054 | 400 | The bandwidth package is frozen. | Contact customer service. |
| CC.1055 | 400 | The bandwidth package has been bound. | Check the bandwidth package information. |
| CC.1056 | 400 | The bandwidth cannot be less than the used bandwidth of the bandwidth package. | Check the used bandwidth of the bandwidth package. |
| CC.1057 | 400 | The account does not have the permissions. | Contact customer service. |
| CC.1061 | 400 | Failed to delete the bandwidth package. | Contact customer service. |
| CC.1062 | 400 | Failed to update the bandwidth package. | Contact customer service. |
| CC.1070 | 400 | An inter-region bandwidth has been assigned for communication between the regions. | Check the inter-region bandwidth. |
| CC.1071 | 400 | The inter-region bandwidth is greater than the bandwidth of the bandwidth package. | Decrease the inter-region bandwidth or increase the bandwidth of the bandwidth package. |
| CC.1072 | 400 | 95th bandwidth billing is not supported for bandwidth packages of cloud connections that are used to connect enterprise routers. | For ER type cloud connection, please bind other types of bandwidth packets. |
| CC.1081 | 400 | Internal Server Error. | Contact customer service. |
| CC.1090 | 400 | The network instance has been loaded to the cloud connection. | Load another network instance. |
| CC.1091 | 400 | The CIDR block of each network instance loaded to the same cloud connection must be unique. | Specify a different CIDR block. |
| CC.1092 | 400 | The network instance is not authorized. | Check the cross-account authorization of the network instance. |
| CC.1093 | 400 | This VPC route is already in use by a resource such as a VPC peering or VPN connection. | Check the routes. |
| CC.1094 | 400 | The enterprise router is unavailable. | Check the enterprise router status. |
| CC.1095 | 400 | The attachment has been created for the enterprise router. | Contact customer service. |
| CC.1096 | 400 | Insufficient quota for enterprise router attachments. | Contact customer service. |
| CC.1110 | 400 | A network instance in the current account is not allowed. | Check the cloud connection. |
| CC.1111 | 400 | The network instance has been authorized. | Check the network instance information. |
| CC.1171 | 400 | The bandwidth package is unavailable. | Contact customer service. |
| CC.1250 | 400 | No enterprise project specified. | Specify an enterprise project when creating resources. |
| CC.1269 | 400 | An enterprise project is specified. | Do not specify an enterprise project when creating resources. |
| CC.1290 | 400 | Insufficient quota for cloud connections. | Contact customer service. |
| CC.1291 | 400 | Insufficient quota for network instances that can be loaded in the region. | Contact customer service. |
| CC.1292 | 400 | Insufficient quota for regions where network instances can be loaded to the cloud connection. | Contact customer service. |
| CC.1293 | 400 | Insufficient quota for cloud connection routes. | Contact customer service. |
| CC.1380 | 400 | The resource is being processed. | Try again later. |
| CC.1390 | 400 | You have not agreed to the Cloud Connect Service Disclaimer and cannot perform operations on resources in regions outside the Chinese mainland. | Read and agree to the disclaimer on the Cloud Connect console. |
| GCN.100001 | 400 | Incorrect parameter: marker. | Check the parameter. |
| GCN.100002 | 400 | No enterprise project ID is allowed for an account with Enterprise Project disabled. | Enter correct resource information. |
| GCN.100004 | 400 | Failed to call the Enterprise Router API. | Contact customer service. |
| GCN.100008 | 400 | Failed to call the cloud connection API. | Contact customer service. |
| GCN.100009 | 400 | Failed to call the Enterprise Project Management API. | Contact customer service. |
| GCN.100101 | 400 | This tag is already added to the central network. | Do not create the resource repeatedly. |
| GCN.100103 | 400 | The central network is being processed. | Try again later. |
| GCN.100104 | 400 | The central network is being processed or created, or failed to be created. | Contact customer service. |
| GCN.100105 | 400 | Failed to delete the central network. There are attachments on the central network. | Delete the attachments first. |
| GCN.100106 | 400 | The existing policy cannot be canceled because it has attachments. | Delete the attachments first. |
| GCN.100108 | 400 | Failed to create the central network. The enterprise router is in use on another central network. | Enter correct resource information. |
| GCN.100109 | 400 | Failed to create the central network. The plane name does not meet the requirements. | Enter correct resource information. |
| GCN.100110 | 400 | Failed to create the central network. The enterprise router route table does not meet the requirements. | Enter correct resource information. |
| GCN.100111 | 400 | Failed to create the central network. The excluded connection does not meet the requirements. | Enter correct resource information. |
| GCN.100112 | 400 | Failed to update the central network. The update information does not meet the requirements. | Enter correct resource information. |
| GCN.100114 | 400 | Failed to create the central network. The default plane name does not meet the requirements. | Enter correct resource information. |
| GCN.100115 | 400 | This is not the default route table of the shared enterprise router. | Enter correct resource information. |
| GCN.100301 | 400 | Failed to create the central network policy. The plane name does not meet the requirements. | Enter correct resource information. |
| GCN.100302 | 400 | Failed to create the central network policy. The enterprise router route table does not meet the requirements. | Enter correct resource information. |
| GCN.100303 | 400 | Failed to create the central network policy. The excluded connection does not meet the requirements. | Enter correct resource information. |
| GCN.100304 | 400 | The policy has been applied. | Do not apply the policy repeatedly. |
| GCN.100305 | 400 | This policy is being created or has been applied. | Try again later. |
| GCN.100307 | 400 | Failed to apply the central network policy. The enterprise router is in use on another central network. | Enter correct resource information. |
| GCN.100309 | 400 | Failed to apply the central network policy. The enterprise router has attachments. | Delete the attachments first. |
| GCN.100602 | 400 | The central network attachment already exists. | Do not create the resource repeatedly. |
| GCN.100603 | 400 | The central network attachment is being operated. | Try again later. |
| GCN.100706 | 400 | The global DC gateway attachment is being created. | Do not create the resource repeatedly. |
| GCN.100707 | 400 | The enterprise router and global DC gateway have been added to the central network. | Do not create the resources repeatedly. |
| GCN.100708 | 400 | The central network does not have a plane. | Enter correct resource information. |
| GCN.100709 | 400 | The central network has multiple planes. | Specify the default plane. |
| GCN.100711 | 400 | Failed to create the attachment. The global DC gateway has been added to the central network. | Enter valid parameters. |
| GCN.100712 | 400 | Failed to create the attachment. The enterprise router has been added to the central network. | Enter valid parameters. |
| GCN.100713 | 400 | Global DC gateways cannot be attached to shared enterprise routers. | Do not use a shared enterprise router. |
| GCN.100714 | 400 | Route tables of a shared enterprise router cannot be added to a central network as attachments. | Do not use a shared enterprise router. |
| GCN.100717 | 400 | The two enterprise routers to be connected cannot be the same. | Enter correct resource information. |
| GCN.100718 | 400 | The enterprise router is not attached to a central network. | Enter correct resource information. |
| GCN.100719 | 400 | Enterprise router route tables in the two regions cannot be added to the central network as attachments. | Contact customer service. |
| GCN.100720 | 400 | Failed to create the attachment. The global DC gateway has been attached to an enterprise router in the region. | Contact customer service. |
| GCN.100722 | 400 | The enterprise router already exists on the central network. | Enter correct resource information. |
| GCN.100723 | 400 | The enterprise router has been added to a central network as an attachment. | Do not create the resource repeatedly. |
| GCN.101502 | 400 | Failed to assign the cross-site connection bandwidth. This is not a cross-site connection. | Enter correct resource information. |
| GCN.101504 | 400 | Failed to assign the cross-site connection bandwidth. The instances to be connected cannot be empty. | Contact customer service. |
| GCN.101505 | 400 | Failed to assign the cross-site connection bandwidth. Invalid parameter: bandwidth_type. | Enter valid parameters. |
| GCN.101506 | 400 | Failed to update the cross-site connection bandwidth. The central network connection is being processed. | Try again later. |
| GCN.101507 | 400 | Failed to configure the central network connection. | Contact customer service. |
| GCN.101705 | 400 | Failed to update the global connection bandwidth. The new bandwidth cannot be less than the existing bandwidth. | Check the used bandwidth of the global connection bandwidth. |
| GCN.101711 | 400 | Failed to assign the cross-site connection bandwidth. The specified bandwidth exceeds the remaining global connection bandwidth. | Enter valid parameters. |
| GCN.101716 | 400 | The central network attachment is being processed. | Try again later. |
| GCN.101901 | 400 | The enterprise router is unavailable. | Check the status of the enterprise router. |
| GCN.101902 | 400 | The enterprise router route table is unavailable. | Check the status of the enterprise router route table. |
| GCN.101906 | 400 | The two enterprise routers have been added to the central network as attachments. | Do not create the resource repeatedly. |
| GCN.102101 | 400 | The number has reached the maximum allowed. | Contact customer service. |
| GCN.102501 | 400 | The feature is not enabled. | Contact customer service. |
| GCN.102502 | 400 | The feature is not enabled in the regions. | Contact customer service. |
| CC.1003 | 401 | Invalid account. | Check the account. |
| CC.1004 | 403 | You do not have permission to operate. | Contact customer service. |
| CC.1002 | 404 | The resource was not found. | Enter correct resource information. |
| GCN.100003 | 404 | An enterprise project ID is required for an account with Enterprise Project enabled. | Enter correct resource information. |
| GCN.100102 | 404 | The central network was not found. | Enter correct resource information. |
| GCN.100306 | 404 | The central network policy was not found. | Enter correct resource information. |
| GCN.100308 | 404 | The central network policy was not found. | Enter correct resource information. |
| GCN.100501 | 404 | The central network plane was not found. | Enter correct resource information. |
| GCN.100601 | 404 | The central network attachment was not found. | Enter correct resource information. |
| GCN.100705 | 404 | The global DC gateway attachment was not found. | Enter correct resource information. |
| GCN.100710 | 404 | Invalid central network plane. | Enter correct resource information. |
| GCN.100721 | 404 | There are no route tables on the central network plane. | Contact customer service. |
| GCN.101501 | 404 | The central network connection was not found. | Enter correct resource information. |
| GCN.101709 | 404 | Failed to query the global connection bandwidth. | Enter correct resource information. |
| GCN.101715 | 404 | No enterprise router attachment was found on the central network. | Enter correct resource information. |
| GCN.101903 | 404 | The enterprise router was not found. | Enter correct resource information. |
| GCN.101904 | 404 | The enterprise router attachment was not found. | Enter correct resource information. |
| GCN.101905 | 404 | The enterprise router route table was not found. | Enter correct resource information. |
| CC.1005 | 409 | The resource already exists. | Do not create it repeatedly. |
| GCN.101707 | 409 | Failed to delete the global connection bandwidth. The central network is in use. | Unbind the global connection bandwidth first. |
| CC.1000 | 500 | Internal Server Error. | Contact customer service. |
| CC.1251 | 500 | Internal Server Error. | Contact customer service. |
| GCN.101907 | 500 | The enterprise router attachment is unavailable. | Contact customer service. |

