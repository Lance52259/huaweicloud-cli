# DNS (DNS) Error Codes

This file is the model error code table for all operations of the service DNS. The "Common Error Codes" section of each operation document references this file.

| Error Code | HTTP Status | Description | Solution |
| --- | --- | --- | --- |
| DNS.0000 |  | Unknown error. | Retry the operation. If the error persists, contact customer service. |
| DNS.0001 |  | Internal error. | Retry the operation. If the error persists, contact customer service. |
| DNS.0002 |  | Invalid request. | Check empty or invalid request parameters. |
| DNS.0003 |  | DB exception. | Retry the operation. If the error persists, contact customer service. |
| DNS.0004 |  | No record sets found. | Check whether the resource is available. |
| DNS.0005 |  | Authentication required. | 1. When you call an API, check whether the token is valid.2. Check whether you have operation permission on the requested resources. |
| DNS.0006 |  | The limit parameter is invalid. | Check the value of limit in the request. |
| DNS.0007 |  | The marker parameter is invalid. | Check the value of marker in the request. |
| DNS.0008 |  | The zone of this type is not supported now. | Check the zone type and try again. |
| DNS.0009 |  | The startTime parameter is invalid. | Check the value of startTime in the request. |
| DNS.0010 |  | The endTime parameter is invalid. | Check the value of endTime in the request. |
| DNS.0011 |  | The start parameter is invalid. | Check the value of start in the request. |
| DNS.0012 |  | An error occurred when the VPC service is called. | Retry the operation. If the error persists, contact customer service. |
| DNS.0013 |  | You do not have the permissions to perform this operation using the API. | The project of the requested resource may be frozen. Log in to the IAM console with the account and check whether the project status is normal. |
| DNS.0015 |  | An error occurred when the IAM service is called. | Retry the operation. If the error persists, contact customer service. |
| DNS.0016 |  | This record set already exists. | Check the record set. |
| DNS.0017 |  | The offset parameter is invalid. | Check the value of offset in the request. |
| DNS.0018 |  | Invalid file format. | Download the template to obtain the correct file format. |
| DNS.0021 |  | Failed to obtain the lock. | Failed to obtain the lock. Try again later. |
| DNS.0022 |  | An error occurred when Cloud Eye is called. | Retry the operation. If the error persists, contact customer service. |
| DNS.0023 |  | An error occurred when the Cloud Eye service is called (Read timed out). | Retry the operation. If the error persists, contact customer service. |
| DNS.0024 |  | An error occurred when the Cloud Eye service is called (connection refused). | Retry the operation. If the error persists, contact customer service. |
| DNS.0025 |  | An error occurred when the Cloud Eye service is called (Connect timed out). | Retry the operation. If the error persists, contact customer service. |
| DNS.0027 |  | The file to be uploaded is oversized. | The file you are trying to upload is oversized. Please ensure that the file size does not exceed the limit and upload again. |
| DNS.0028 |  | Invalid version number. | Retry the operation. If the error persists, contact customer service. |
| DNS.0029 |  | The record parameter is invalid. | Check the value of offset in the request. |
| DNS.0030 |  | This operation is not allowed for the requested resource. | Check whether you have operation permission on the requested resources. |
| DNS.0031 |  | You do not have permissions to perform this operation. | 1. When you call an API, check whether the token is valid.2. Check whether you have operation permissions on the requested resources. |
| DNS.0034 |  | The system fails to call the BSS service. | Retry the operation. If the error persists, contact customer service. |
| DNS.0035 |  | The system fails to call CloudSite. | Retry the operation. If the error persists, contact customer service. |
| DNS.0036 |  | The system fails to call the Neutron service. | Retry the operation. If the error persists, contact customer service. |
| DNS.0037 |  | This function is unavailable. | This function is temporarily unavailable. Please check your operation or contact customer service. |
| DNS.0040 |  | Your account has not completed real-name authentication. | Complete real-name authentication and try again. |
| DNS.0041 |  | Invalid project ID. | Check the project ID. |
| DNS.0043 |  | The request parameter is not supported. | Check the request parameter. |
| DNS.0044 |  | Empty request parameter. | Check the request parameter. |
| DNS.0045 |  | The number of line filtering parameters exceeds the limit. | Check the line filtering parameters. |
| DNS.0201 |  | The email address is invalid. | Check the email address in the request. |
| DNS.0202 |  | Invalid domain name. | 1. Check whether the domain name format is correct. 2. Ensure that the domain name is a top-level or public second-level domain name. |
| DNS.0203 |  | Invalid TTL value. | Check the TTL value in the request. If the limit does not meet your requirements, contact customer service. |
| DNS.0204 |  | Invalid zone type. | Check whether the zone type you specified is supported. |
| DNS.0205 |  | No pools available. | Contact customer service. |
| DNS.0206 |  | Invalid zone description. The description can contain up to 255 characters. | Check the zone description in the request. |
| DNS.0207 |  | No views available. | Contact customer service. |
| DNS.0208 |  | This zone already exists. | Check whether the requested zone already exists. |
| DNS.0209 |  | The zone is not in the normal state. | The zone status is not stable. Try again later. |
| DNS.0210 |  | The domain name is used by the system. | Check the domain name in the request. |
| DNS.0211 |  | The domain name is used by another tenant. | Check the domain name in the request. |
| DNS.0212 |  | This VPC has already been associated with the zone. | Check whether the VPC has been associated with the private zone. |
| DNS.0213 |  | The domain name has been suspended. | Check the zone status. |
| DNS.0214 |  | The zone is not in the normal state. | Check the zone status. If it is not normal, you cannot perform operations. |
| DNS.0215 |  | The domain name conflicts with that of another tenant. | Delegate the subdomain under a primary domain. |
| DNS.0216 |  | Invalid target account. | Check the target account. |
| DNS.0217 |  | Target account not found. | Check the target account. |
| DNS.0218 |  | The target account does not support zone transfer. | Check that the target account has completed real-name authentication and is unfrozen. |
| DNS.0219 |  | Zone transfer task already exists. | Zone transfer task already exists. Do not perform the operation again. |
| DNS.0220 |  | The ID of the zone transfer task invalid. | Check the ID of the zone transfer task. |
| DNS.0221 |  | The zone cannot be transferred because it contains record sets with custom lines. | Handle the record sets with custom lines as needed. |
| DNS.0222 |  | The zone cannot be transferred because it contains record sets associated with health checks. | Disassociate the record sets from health checks. |
| DNS.0223 |  | The task for adding zones in batches already exists. | The task for adding zones in batches already exists. Do not perform the operation again. |
| DNS.0224 |  | Subdomain authorization task not found. | Check the ID of the subdomain authorization task or domain. |
| DNS.0225 |  | No domain name conflicts with that of another tenant. | Subdomain name authorization not required. |
| DNS.0226 |  | The domain name is being verified using a TXT record set. | The domain name is being verified using a TXT record set. Do not perform the operation again. |
| DNS.0227 |  | The batch modification task already exists. | The batch modification task already exists. Do not perform the operation again. |
| DNS.0230 |  | The recursive resolution proxy of subdomains is invalid. | Check the recursive resolution proxy for subdomains. |
| DNS.0231 |  | The zone has been shared by RAM and cannot be deleted. | Cancel zone sharing and try again. |
| DNS.0232 |  | Account restricted. | Contact customer service. |
| DNS.0233 |  | Batch task not found. | Check that the task ID is valid and not deleted.  |
| DNS.0301 |  | Invalid zone ID. | Check the zone ID in the request. |
| DNS.0302 |  | This zone not found. | Check the zone of the requested record set. |
| DNS.0303 |  | Invalid record set TTL value. | Check the TTL value in the request. |
| DNS.0304 |  | Invalid record set name. | Check whether the record set name is a valid domain name ended with the zone name. |
| DNS.0305 |  | Invalid record set description. The description can contain up to 255 characters. | Check the record set description in the request. |
| DNS.0307 |  | Invalid record set type. | Check whether the record set type you specified is supported. |
| DNS.0308 |  | Invalid record set value. | Check whether the record set value you specified is well-formatted. |
| DNS.0309 |  | Invalid record set ID. | Check the record set ID in the request. |
| DNS.0310 |  | Invalid tenant ID. | Check whether the tenant ID is empty or in incorrect format. |
| DNS.0311 |  | Invalid domain ID. | Check whether the domain ID is empty or in incorrect format. |
| DNS.0312 |  | This record set already exists. | Check whether the record set name already exists. |
| DNS.0313 |  | This record set not found. | Check the requested record set. |
| DNS.0314 |  | The record set is not in a steady state. | Check the record set status. If it is not stable, you cannot perform operations. |
| DNS.0315 |  | Invalid status. | Check the status in the request. |
| DNS.0317 |  | This record set is a default one and cannot be deleted. | Check whether the record set to be deleted is created by default. |
| DNS.0318 |  | This record set is a default one and cannot be updated. | Check whether the record set to be updated is created by default. |
| DNS.0319 |  | The TTL value is out of range. The value ranges from {minTTL} to {maxTTL}. | Check the TTL value in the request. If the limit does not meet your requirements, contact customer service. |
| DNS.0320 |  | The domain name levels have reached the maximum allowed. | Check the domain name level in the request. |
| DNS.0321 |  | The subdomain levels have been out of MAX count. The maximum is {maxLevel}. | Check the subdomain in the request. |
| DNS.0323 |  | The weight must range from 0 to 100. | Change the weight value. |
| DNS.0324 |  | You cannot perform this operation on a default record set. | You cannot perform this operation on a default record set. |
| DNS.0325 |  | The resolution line for record sets in this type of zones must be default_view. | Change the resolution line in the request. |
| DNS.0326 |  | The number of batch creation requests has reached the limit. | Modify the request parameter. |
| DNS.0327 |  | The number of batch deletion requests has reached the limit. | Modify the request parameter. |
| DNS.0328 |  | There are record sets that have no weights configured. | There are record sets that have no weights configured. |
| DNS.0329 |  | The number of requested resources has reached the limit. | Modify the request parameter. |
| DNS.0330 |  | The domain name of parameter alias is invalid. | Check the value of alias in the request. |
| DNS.0331 |  | The resource type of parameter alias is invalid. | Check the resource type of the alias. |
| DNS.0332 |  | The alias domain name must be hosted on the DNS server. | Check the value of alias in the request. |
| DNS.0333 |  | Alias records are not supported. | Contact customer service. |
| DNS.0334 |  | The record set is not in the normal state. | Check whether the record set status. If it is not normal, you cannot perform operations for it. |
| DNS.0335 |  | Duplicate record sets. | Check whether there are duplicate record sets in the domain name. |
| DNS.0336 |  | The type of the zone that hosts the record set is invalid. | Check the type of the record set. |
| DNS.0338 |  | An error occurred when the ICP filing service is called. | Retry the operation. If the error persists, contact customer service. |
| DNS.0339 |  | Domain name not licensed. | Access the ICP filing service on Huawei Cloud and try again. |
| DNS.0341 |  | Alias record sets cannot be operated. | Select another domain name or record set. |
| DNS.0342 |  | An MX record set with the same name already exists. Add the new value to the existing record set. | An MX record set with the same name already exists. Add your new values to the existing record set. |
| DNS.0401 |  | Invalid quota type. | Check the quota type in the request. |
| DNS.0402 |  | Invalid quota value. | Invalid quota value. Contact customer service. |
| DNS.0403 |  | Insufficient record set quota. | Check whether the number of record sets has reached the limit. If the limit does not meet your requirements, contact customer service. |
| DNS.0404 |  | Insufficient zone quota. | Check whether the number of zones has reached the limit. If the limit does not meet your requirements, contact customer service. |
| DNS.0405 |  | Insufficient PTR record quota. | The number of PTR records has reached the limit. If the limit does not meet your requirements, contact customer service. |
| DNS.0406 |  | Insufficient inbound endpoint quota. | Check whether the number of inbound endpoints has reached the limit. If the limit does not meet your requirements, contact customer service. |
| DNS.0407 |  | Insufficient outbound endpoint quota. | The number of outbound endpoints has reached the upper limit. If the limit does not meet your requirements, contact customer service. |
| DNS.0408 |  | Insufficient custom line quota. | The number of custom lines has reached the limit. If the limit does not meet your requirements, contact customer service. |
| DNS.0409 |  | Insufficient line group quota. | The number of line groups has reached the limit. If the limit does not meet your requirements, contact customer service. |
| DNS.0410 |  | Insufficient endpoint rule quota. | Contact customer service. |
| DNS.0411 |  | Insufficient URL resource quota. | Contact customer service. |
| DNS.0501 |  | Invalid PTR record ID. | Check whether the PTR record ID is empty or in incorrect format. |
| DNS.0502 |  | The EIP not found. | Check whether the EIP is available. |
| DNS.0503 |  | The PTR record is not in a steady state. | Check the PTR record status. If it is not stable, you cannot perform operations. |
| DNS.0504 |  | Invalid EIP ID. | Check whether the EIP ID is empty or in incorrect format. |
| DNS.0505 |  | Invalid domain name in the PTR record. | Check the domain name in the PTR record. |
| DNS.0506 |  | Invalid PTR record TTL value. The value ranges from 1 to 2147483647. | Check whether the PTR record TTL value has reached the limit. |
| DNS.0507 |  | This PTR record not found. | Check the requested PTR record. |
| DNS.0508 |  | Invalid PTR record description. The description can contain up to 255 characters. | Check whether the PTR record description in the request exceeds 255 characters. |
| DNS.0509 |  | Too many domain names configured for a PTR record. | Check the number of domain names configured for the PTR record. |
| DNS.0510 |  | The zone has been associated. | Check the associated zone. |
| DNS.0511 |  | The global EIP not found. | Check the global EIP. |
| DNS.0512 |  | The global EIP type is invalid. | Check the type of the global EIP. |
| DNS.0513 |  | The global EIP ID is invalid. | Check the ID of the global EIP. |
| DNS.0514 |  | The global EIP or IP address range does not match its ID. | Check the global EIP or IP address range. |
| DNS.0515 |  | An error occurred when the Global EIP service is called. | Retry the operation. If the error persists, contact customer service. |
| DNS.0601 |  | Invalid region. | Check the value of region in the request. |
| DNS.0602 |  | Invalid floating IP address. | Check the floating IP address in the request. |
| DNS.0603 |  | Invalid input. | Check whether the request parameter is empty. |
| DNS.0604 |  | The interval parameter is invalid. | Check the value of interval in the request. |
| DNS.0608 |  | This resource is in use. | Check whether the resource is in use. |
| DNS.0701 |  | Invalid VPC. | Check the VPC ID and region in the request. |
| DNS.0702 |  | Invalid VPC ID. | Check the VPC ID. |
| DNS.0704 |  | The zone is not associated with the VPC. | Check whether the zone and VPC are normally associated. |
| DNS.0705 |  | No VPCs are associated with this zone. | Associate a VPC with the zone. |
| DNS.0706 |  | You are not allowed to disassociate this VPC because this is the last VPC associated with this zone. | Associate another VPC with the zone and then disassociate the previous one. |
| DNS.0707 |  | The VPC is not associated with the zone. | Check whether the VPC is associated with the zone. |
| DNS.0708 |  | This VPC cannot be disassociated because it is being associated with the zone. | Check the association between the zone and VPC. Disassociate them when the status is stable. |
| DNS.0709 |  | This VPC cannot be disassociated because this is the only normal VPC associated with this zone. | Check whether other VPCs are normally associated with the zone. If no, perform the following operations:1. Disassociate VPCs in abnormal association state.2. Associate another VPC.3. Disassociate the required VPC. |
| DNS.0710 |  | Invalid VPC endpoint configuration. | Check the region in the request. If the region is correct, contact customer service. |
| DNS.0711 |  | This VPC not found. | Log in to the VPC console and check whether the VPC exists. |
| DNS.0712 |  | The port ID is invalid. | Check whether the port ID in the request is empty. |
| DNS.0805 |  | Failed to check the VPC validity. | Retry the operation. If the error persists, contact customer service. |
| DNS.0806 |  | The line cannot be operated. | Check the line and confirm that the DNS version supports the line. |
| DNS.0807 |  | The default line cannot be operated. | Check the line. |
| DNS.0901 |  | The name server not found. | Contact customer service. |
| DNS.1001 |  | Insufficient tag quota. | The number of tags has reached the limit. If the limit does not meet your requirements, contact customer service. |
| DNS.1002 |  | Invalid resource type. | Check the resource type in the request. |
| DNS.1003 |  | Invalid tag. | Check the tag in the request. |
| DNS.1004 |  | Invalid system tag. | Check the system tag. |
| DNS.1005 |  | Insufficient permissions. | Check the tag parameter. |
| DNS.1006 |  | OS tags are not supported. | Check the tag parameter. |
| DNS.1007 |  | Only one system tag or custom tag can be entered. | Check the tag parameter. |
| DNS.1102 |  | Invalid health check ID. | Change the health check ID in the request. |
| DNS.1103 |  | This health check is disabled. | 1. Check whether the health check is disabled.2. Enable the health check. |
| DNS.1104 |  | This record set has already been associated with a health check. | One record set can be associated with only one health check. |
| DNS.1105 |  | Check whether there is health check associated with this record set. | Check whether there is health check associated with this record set. |
| DNS.1106 |  | The health check cannot be found. | Change the health check ID in the request. |
| DNS.1107 |  | Insufficient health check quota. | Contact customer service. |
| DNS.1108 |  | The health check cannot be associated the record set because its network plane does not match the zone type of the record set. | Change the ID of the health check to be associated. |
| DNS.1109 |  | This health check is in detecting status and not available currently. | This health check is in detecting status and not available currently. Try again later. |
| DNS.1110 |  | Invalid health check region configuration. | Contact customer service. |
| DNS.1204 |  | Invalid zone. | Check the zone. |
| DNS.1206 |  | The zone not found. | Check the zone. |
| DNS.1214 |  | Invalid resource type. | Check the resource type. |
| DNS.1301 |  | Failed to obtain data from the uploaded file. | Check the uploaded file. |
| DNS.1302 |  | The uploaded file is empty. | Check the uploaded file. |
| DNS.1303 |  | Only .xlsx files are supported. | Check the uploaded file. |
| DNS.1304 |  | Invalid task ID. | Check the task ID. |
| DNS.1305 |  | Invalid record set type. | Check the task ID. |
| DNS.1401 |  | Invalid package name. | Check the package name. |
| DNS.1402 |  | Failed to purchase the package. | Check the package name. |
| DNS.1403 |  | The package not found. | Check the package ID. |
| DNS.1502 |  | Invalid subnet ID. | Check the subnet ID. |
| DNS.1503 |  | Invalid endpoint direction. | Check the endpoint direction. |
| DNS.1504 |  | The endpoint name already exists. | Change the endpoint name. |
| DNS.1505 |  | The IP address is not in the subnet. | Enter an IP address in the subnet. |
| DNS.1506 |  | The IP address already exists. | Change the IP address. |
| DNS.1507 |  | The IP address is in use. | Change the IP address. |
| DNS.1508 |  | The subnets do not belong to the same VPC. | Check the subnet information. |
| DNS.1509 |  | Invalid endpoint ID. | Enter a correct endpoint ID. |
| DNS.1510 |  | The endpoint not found. | Check the endpoint ID. |
| DNS.1511 |  | The IP address not found. | Change the IP address. |
| DNS.1512 |  | Invalid VPC port. | Retry the operation. If the error persists, contact customer service. |
| DNS.1513 |  | Invalid VPC host. | Retry the operation. If the error persists, contact customer service. |
| DNS.1514 |  | Invalid IP address quantity. | Check whether the number of IP addresses is in the range of 2 to 6. |
| DNS.1515 |  | Invalid IP address. | Check the IP address you entered. |
| DNS.1516 |  | The IP address is a network address or broadcast address. | Check whether the IP address you entered is a broadcast address or network address. |
| DNS.1517 |  | No IP address is available in the subnet. | Check the subnet. |
| DNS.1519 |  | Duplicate endpoint rule name. | Check the endpoint rule name. |
| DNS.1522 |  | The endpoint is not in the normal state. | Check whether the endpoint status. If it is not normal, you cannot perform operations for it. |
| DNS.1523 |  | Endpoint rule not found. | Check the endpoint rule. |
| DNS.1524 |  | The endpoint has been associated with an endpoint rule. | Delete the associated endpoint rule and try again. |
| DNS.1525 |  | Invalid endpoint rule ID. | Check the endpoint rule ID. |
| DNS.1527 |  | The current zone has non-default record sets. | Delete the non-default record sets and try again. |
| DNS.1528 |  | The endpoint rule has been shared by RAM and cannot be deleted. | Cancel the sharing of the endpoint rule. |
| DNS.1601 |  | Invalid resolution line ID. | Check the resolution line ID in the request.  |
| DNS.1602 |  | Invalid resolution line name. | Check the resolution line name in the request. |
| DNS.1603 |  | The resolution line name has been used. | Change the resolution line name in the request. |
| DNS.1604 |  | The resolution line not found. | Check the resolution line in the request. |
| DNS.1605 |  | Invalid IP address range. | Check the IP address range in the request. |
| DNS.1606 |  | The IP address ranges overlap. | 1. Check whether the IP address ranges in the request overlap each other.2. Check whether the IP address ranges overlap those in other lines. |
| DNS.1607 |  | The resolution line is in the unstable state. | Retry the operation. If the error persists, contact customer service. |
| DNS.1608 |  | The number of IP address ranges has reached the limit. | Check the number of IP address ranges in the request. |
| DNS.1702 |  | The line group contains invalid lines. | Check the line group. |
| DNS.1704 |  | Duplicate line group name. | Check the line group name. |
| DNS.1706 |  | The line group contains duplicate lines. | Check the line group. |
| DNS.1707 |  | Line group not found. | Check the line group. |
| DNS.1708 |  | The line groups linked to record sets with the same name and type have overlapping lines. | Check the line groups or record sets. |
| DNS.1709 |  | The line groups linked to record sets with the same name and type have overlapping lines. | Check the line groups or record sets. |
| DNS.1710 |  | The line group has been bound to a record set. | Modify the line of the record set and try again. |
| DNS.1711 |  | The line name conflicts with the preset line name. | Enter another line name. |
| DNS.1801 |  | The IAM PDP service cannot be properly called. | Retry the operation. If the error persists, contact customer service. |
| DNS.1802 |  | Insufficient permissions. | Check the permissions of the user group. |
| DNS.1901 |  | Invalid EPS endpoint configuration. | Contact customer service. |
| DNS.1902 |  | An error occurred when the EPS service is called. | Retry the operation. If the error persists, contact customer service. |
| DNS.1904 |  | The enterprise project is disabled. | Check the enterprise project. |
| DNS.1905 |  | Invalid enterprise project ID. | Check the enterprise project ID. |
| DNS.2000 |  | Invalid endpoint configuration for the quota management service. | Contact customer service. |
| DNS.2001 |  | An exception occurred when the quota management service is called. | Contact customer service. |
| DNS.2002 |  | Insufficient tenant resource quota. | The number of resources has reached the limit. If the limit does not meet your requirements, contact customer service. |
| DNS.2003 |  | Operation failed. The zone is frozen due to security reasons. | Check the zone status. If the zone is frozen due to security reasons, you cannot perform operations on it. |
| DNS.2005 |  | Operation failed. The zone is frozen due to security reasons. | Check the zone status. If the zone is frozen due to security reasons, you cannot perform operations on it. |
| DNS.2006 |  | Operation failed. The zone is frozen. | Check the zone status. If the zone is frozen, you cannot perform operations on it. |
| DNS.2008 |  | Invalid resource ID. | Check the resource ID. |
| DNS.2200 |  | An error occurred when the LTS service is called. | Retry the operation. If the error persists, contact customer service. |
| DNS.2201 |  | Invalid log group ID. | Check the log group ID. |
| DNS.2202 |  | Invalid log stream ID. | Check the log stream ID.  |
| DNS.2203 |  | Invalid access log ID. | Check the access log ID. |
| DNS.2204 |  | Access log not found. | Check the access log. |
| DNS.2205 |  | The VPC has been associated with another access log. | Check the VPC. |
| DNS.2206 |  | The access log has been associated with a VPC. | Disassociate the VPC and try again. |
| DNS.2207 |  | The VPC has been associated with the access log. | Do not perform the operation repeatedly. |
| DNS.2210 |  | An access log must be associated with at least one VPC. | If the access log is no longer used, delete it. |
| DNS.2211 |  | The access log is not associated with a VPC. | Check the access log. |
| DNS.2301 |  | DNSSEC is not enabled for the zone. | Check the zone. |
| DNS.2302 |  | DNSSEC has been enabled for the zone. | Do not perform the operation repeatedly. |
| DNS.2303 |  | DNSSEC has been enabled for the zone, and the zone cannot be migrated. | To migrate domain names, disable DNSSEC first. |
| DNS.2304 |  | Invalid DNSSEC algorithm. | Retry the operation. If the error persists, contact customer service. |
| DNS.2305 |  | The zone already has a DS record set configured and cannot be deleted. | To delete the zone, delete the DS record set from the domain name registrar first. |
| DNS.9903 |  | No available VTEP IP address. | Retry the operation. If the error persists, contact customer service. |
| DNS.9905 |  | Invalid availability parameter. | Retry the operation. If the error persists, contact customer service. |
| DNS.9906 |  | Invalid VTEP ID. | Retry the operation. If the error persists, contact customer service. |
| DNS.9907 |  | Invalid route information. | Retry the operation. If the error persists, contact customer service. |

