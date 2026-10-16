# SDRS (SDRS) Error Codes

This file is the model error code table for all operations of the service SDRS. The "Common Error Codes" section of each operation document references this file.

| Error Code | HTTP Status | Description | Solution |
| --- | --- | --- | --- |
| SDRS.0001 |  | The tenant ID is invalid. | Use a valid tenant ID. |
| SDRS.0002 |  | The tenant token is invalid. | Use a valid token. |
| SDRS.0003 |  | The tenant roles are invalid. | Check whether the tenant has the desired roles. If there are no desired roles, add them for the tenant. Check whether the roles have the required permissions using IAM. |
| SDRS.0004 |  | The user does not have the required permissions to invoke the interface. | Add the required permissions for the user. Check whether the roles of the user have the required permissions using IAM. |
| SDRS.0005 |  | The user does not have the permission to perform the operation. | Add the required operation permission. |
| SDRS.0201 |  | The request parameters are invalid. | Use valid request parameters. |
| SDRS.0202 |  | The name is invalid. | Use a valid name. |
| SDRS.0203 |  | The AZ is invalid. | Use a valid AZ. |
| SDRS.0204 |  | The VPC is invalid. | Use a valid VPC. |
| SDRS.0205 |  | The domain ID is invalid. | Use a valid domain ID. |
| SDRS.0206 |  | The action is invalid. | Use a valid action. |
| SDRS.0207 |  | The protection group ID is invalid. | Use a valid protection group ID. |
| SDRS.0208 |  | The protected instance ID is invalid. | Use a valid protected instance ID. |
| SDRS.0209 |  | The status is incorrect. | Ensure that the status is correct. |
| SDRS.0210 |  | The server ID is invalid. | Use a valid server ID. |
| SDRS.0211 |  | The disk ID is invalid. | Use a valid disk ID. |
| SDRS.0212 |  | The description is invalid. | Use a valid description. |
| SDRS.0213 |  | The replication pair ID is invalid. | Use a valid replication pair ID. |
| SDRS.0214 |  | The replication pair status is incorrect. | Ensure that the replication status is correct. |
| SDRS.0215 |  | The replication consistency group ID is invalid. | Use a valid replication consistency group ID. |
| SDRS.0216 |  | The preferred AZ is invalid. | Use a valid AZ as the preferred AZ. |
| SDRS.0217 |  | The DR drill type is invalid. | Use a valid DR drill type. |
| SDRS.0218 |  | The cluster ID is invalid. | Use a valid cluster ID. |
| SDRS.0219 |  | The IP address is invalid. | Use a valid IP address. |
| SDRS.0221 |  | Invalid limit value. The value must be greater than 0 or less than 1000. | Use a valid limit value. |
| SDRS.0222 |  | Invalid offset value. The value cannot be negative and must be an integer. | Use a valid offset value. |
| SDRS.0223 |  | Invalid NIC ID. | Use a valid NIC ID. |
| SDRS.0224 |  | The replication model is invalid. | Use a valid replication model. |
| SDRS.0225 |  | The volume has been frozen. | Use a volume that is not frozen. |
| SDRS.0226 |  | The number of IDs exceeds the upper limit. | Set an ID list with at most 30 IDs. |
| SDRS.0227 |  | dedicated_host_id is invalid. | Use valid dedicated_host_id. |
| SDRS.0228 |  | The tenancy value is invalid. | tenancy can be set only to shared or dedicated. |
| SDRS.0231 |  | You do not have the permission to access the source AZ. | Contact the administrator to obtain the permission. |
| SDRS.0232 |  | You do not have the permission to access the target AZ. | Contact the administrator to obtain the permission. |
| SDRS.0233 |  | No active-active domain is available. | Contact the administrator to obtain the permission. |
| SDRS.0301 |  | The quota resource name is invalid. | Use a valid quota resource name. |
| SDRS.0302 |  | The quota value is invalid. | Use a valid quota value. |
| SDRS.0303 |  | The quota value is less than the quantity of used resources. | Use a valid quota value. |
| SDRS.0304 |  | The quota value is greater than the maximum value or less than the minimum value. | Use a valid quota value. |
| SDRS.0305 |  | The protection group quota is insufficient. | Contact the customer service to obtain technical support to modify the protection group quota. |
| SDRS.0306 |  | The replication pair quota is insufficient. | Contact the customer service to obtain technical support to modify the replication pair quota. |
| SDRS.1001 |  | The protection group cannot be deleted because it contains a protected instance. | Delete the protected instance from the protection group and then delete the protection group. |
| SDRS.1002 |  | The operation is not allowed for the protection group in the current state. | Perform this operation in the correct state and be clear about the operation constraints. |
| SDRS.1003 |  | The protection group cannot be deleted due to a DR drill | Delete the DR drill from the protection group and then delete the protection group. |
| SDRS.1010 |  | The protection group cannot be deleted because it contains a replication pair. | Delete the replication pair from the protection group and then delete the protection group. |
| SDRS.1013 |  | The protection group is not found. | Use an available protection group. |
| SDRS.1015 |  | The protection group data is abnormal. | Check the data of the protection group. If the fault persists, contact the customer service to obtain technical support. |
| SDRS.1017 |  | This operation is not allowed because the protection group status is not available. | Perform this operation in the correct state and be clear about the operation constraints. |
| SDRS.1018 |  | This operation is not allowed because the protection status of the protection group is not stopped. | Perform this operation in the correct state and be clear about the operation constraints. |
| SDRS.1019 |  | This operation is not allowed because the protection status of the protection group is not started. | Perform this operation in the correct state and be clear about the operation constraints. |
| SDRS.1020 |  | This operation is not allowed because the protection group status is not available or starting. | Perform this operation in the correct state and be clear about the operation constraints. |
| SDRS.1021 |  | This operation is not allowed because the protection group status is not available, failed-over, or failed-over-back. | Perform this operation in the correct state and be clear about the operation constraints. |
| SDRS.1022 |  | This operation is not allowed because the protection group status is not available, error-failing-over, or error-failing-over-back. | Perform this operation in the correct state and be clear about the operation constraints. |
| SDRS.1023 |  | This operation is not allowed because the protection group status is not available, error-reversing, or error-failing-back. | Perform this operation in the correct state and be clear about the operation constraints. |
| SDRS.1024 |  | This operation is not allowed because the protection group status is not available or protected. | Perform this operation in the correct state and be clear about the operation constraints. |
| SDRS.1025 |  | The priority station value of the protection group is different from that of the protected instance. | Contact the customer service to obtain technical support. |
| SDRS.1026 |  | The priority station value of the protection group is different from that of the replication pair. | Contact the customer service to obtain technical support. |
| SDRS.1027 |  | Failed to enable protection. | Try again. If the fault persists, contact the customer service to obtain technical support. |
| SDRS.1028 |  | Failed to disable protection. | Try again. If the fault persists, contact the customer service to obtain technical support. |
| SDRS.1029 |  | Failed to perform the planned failover for the protection group. | Try again. If the fault persists, contact the customer service to obtain technical support. |
| SDRS.1030 |  | Failed to perform the failover for the protection group. | Try again. If the fault persists, contact the customer service to obtain technical support. |
| SDRS.1032 |  | Failed to enable protection again for the protection group. | Try again. If the fault persists, contact the customer service to obtain technical support. |
| SDRS.1301 |  | The protected instance cannot be deleted in the current state. | Protected instance deletion not allowed in the current state |
| SDRS.1303 |  | The server AZ and the production site AZ of the protection group are different. | Server AZ and production site AZ of the protection group are different |
| SDRS.1304 |  | The VPC of the server is inconsistent with that of the protection group. | VPC of the server inconsistent with that of the protection group |
| SDRS.1305 |  | The server has been used to create a protected instance. | Server already used to create a protected instance |
| SDRS.1306 |  | Failed to create the server. | Failed to create the server |
| SDRS.1307 |  | Failed to delete the server. | Failed to delete the server |
| SDRS.1308 |  | Failed to stop the server. | Failed to stop the server |
| SDRS.1309 |  | The production site disk specifications are inconsistent with the DR site disk specifications. | Inconsistent production site and DR site disk specifications |
| SDRS.1310 |  | The NIC does not exist. | NIC not exist |
| SDRS.1311 |  | The primary NIC cannot be deleted. | Deleting the primary NIC not allowed |
| SDRS.1312 |  | Failed to add the NIC to a protected instance. | Failed to add the NIC to the protected instance |
| SDRS.1313 |  | Failed to delete the NIC from a protected instance. | Failed to delete the NIC from the protected instance |
| SDRS.1314 |  | The protected instance is abnormal. | Abnormal protected instance |
| SDRS.1315 |  | The extension NIC is not found. | Extension NIC not found |
| SDRS.1316 |  | The server is not stopped. | Server not stopped |
| SDRS.1317 |  | Failed to attach the NIC to a protected instance. | Failed to attach the NIC to a protected instance |
| SDRS.1318 |  | Failed to detach the NIC from a protected instance. | Failed to detach the NIC from a protected instance |
| SDRS.1319 |  | The server at the current production site is not stopped. | Server at the current production site not stopped |
| SDRS.1320 |  | The protected instance is not found. | Protected instance not found |
| SDRS.1321 |  | No disk is attached to the server. | No disk attached to the server |
| SDRS.1322 |  | The system disk of the server is abnormal. | Abnormal system disk of the server |
| SDRS.1323 |  | A protected instance cannot be created because the protection group status is not available. | Protected instance creation not allowed because the protection group status not available |
| SDRS.1324 |  | A protected instance cannot be deleted because the protection group status is not available. | Protected instance deletion not allowed because the protection group status not available |
| SDRS.1325 |  | A protected instance cannot be created because the protection group status is not stopped. | Protected instance creation not allowed because the protection group status not stopped |
| SDRS.1326 |  | The server is not found. | Server not found |
| SDRS.1327 |  | The NIC-related operation is not allowed for the protected instance in the current state. | NIC-related operation not allowed for the protected instance state in the current state |
| SDRS.1328 |  | This operation is not allowed because the protected instance status is not available. | Operation not allowed because the protected instance status not available |
| SDRS.1329 |  | Failed to modify the specifications of a protected instance. | Failed to modify protected instance specifications |
| SDRS.1330 |  | If the current production site is not the one specified when the protection group is created, the server at the current production site cannot be deleted. | Server at the current production site cannot be deleted because the current production site not the one specified when the protection group is created |
| SDRS.1331 |  | The EIP failed to be deleted. | Failed to delete the EIP |
| SDRS.1332 |  | The EIP failed to be added. | Failed to add the EIP |
| SDRS.1333 |  | You cannot create the protected instance when the server status is not active or shutoff. | Operation not allowed because the server status is not active or shutoff |
| SDRS.1334 |  | The private IP address is already in use. | Private IP address in the subnet is in use |
| SDRS.1335 |  | The subnet was not found. | Subnet not found |
| SDRS.1336 |  | In the current system, a protected instance cannot be created using a production site server attached with an extension NIC. | Protected instance cannot be created using a production site server attached with an extension NIC in the current system |
| SDRS.1337 |  | The current system does not support the extension NIC to be added to the protected instance. | Current system does not support the extension NIC to be added to the protected instance |
| SDRS.1338 |  | If the current production site is not the one specified when the protection group is created, the elastic IP address of the server at the current production site cannot be deleted. | Failed to delete the EIP of the current production site server because the current production site is not the one specified when the protection group is created |
| SDRS.1339 |  | No system disk is attached to the server. | No system disk attached to the server |
| SDRS.1340 |  | The number of NICs for one protected instance reaches the upper limit. | Number of NICs for one protected instance reaches the upper limit |
| SDRS.1341 |  | This flavor cannot be used for the flavor change. | Another flavor must be used for resizing |
| SDRS.1342 |  | The current DR site server is not stopped. | Current DR site server is not stopped |
| SDRS.1350 |  | Failed to create the protected instance. | Failed to create the protected instance |
| SDRS.1351 |  | Failed to delete the protected instance. | Failed to delete the protected instance |
| SDRS.1352 |  | The current production site server is not stopped. | Current production site server not stopped |
| SDRS.1353 |  | The DR site server specifications do not support protected instance creation. | DR site server specifications not support protected instance creation |
| SDRS.1354 |  | The billing mode of the DR site server in the protected instance is yearly/monthly. Therefore, the DR site server cannot be deleted when you delete the protected instance. | DR site server in protected instance cannot be deleted because the billing mode for the DR site server is yearly/monthly |
| SDRS.1355 |  | Failed to delete the DR site server in the protected instance because the current account is frozen. | Failed to delete the DR site server in the protected instance because the current account is frozen |
| SDRS.1356 |  | The production site server specifications do not support protected instance creation. | Production site server specifications not support protected instance creation |
| SDRS.1357 |  | The production site server is locked by the system. | Production site server locked by system |
| SDRS.1358 |  | The number of protected instances in the protection group reaches the upper limit. | Number of protected instances in the protection group reaches the upper limit |
| SDRS.1359 |  | The production site server is locked by another cloud service. | Production site server locked by another cloud service |
| SDRS.1360 |  | The servers configuration contains an invalid production site server ID. | servers configuration contains an invalid production site server ID |
| SDRS.1361 |  | servers configuration contains a duplicate production site server ID. | servers configuration contains a duplicate production site server ID |
| SDRS.1362 |  | The number of production site servers in the servers configuration exceeds the upper limit. | Number of production site servers in the servers configuration exceeds the upper limit |
| SDRS.1363 |  | The protected_instances configuration contains a duplicate protected instance ID. | protected_instances configuration contains a duplicate protected instance ID |
| SDRS.1364 |  | protected_instances configuration contains IDs of protected instances from different protection groups. | protected_instances configuration contains IDs of protected instances from different protection groups |
| SDRS.1365 |  | Failed to delete the protected instance because a shared replication pair attached to this protected instance is attached to another protected instance. | Failed to delete the protected instance because a shared replication pair attached to this protected instance is attached to another protected instance |
| SDRS.1366 |  | The system does not support creating DR site servers on DeHs. | System not support creating DR site servers on DeHs |
| SDRS.1367 |  | Failed to specify the DeH parameters when you modify specifications of DR site servers not created on DeHs. | Failed to specify the DeH parameters when you modify specifications of DR site servers not created on DeHs |
| SDRS.1368 |  | Failed to specify the DeH parameters when you modify specifications of production site servers not created on DeHs. | Failed to specify the DeH parameters when you modify specifications of production site servers not created on DeHs |
| SDRS.1369 |  | The DeH ID of the DR site server is empty. | DeH ID of the DR site server is empty |
| SDRS.1370 |  | The DeH ID of the production site server is empty. | DeH ID of the production site server is empty |
| SDRS.1371 |  | dedicated_host_id cannot be specified when tenancy is set to shared. | dedicated_host_id cannot be specified when tenancy is set to shared |
| SDRS.1372 |  | Failed to find the DeH. | DeH not found |
| SDRS.1373 |  | The DeH AZ and the DR site AZ of the protection group are different. | DeH AZ and the DR site AZ of the protection group are different |
| SDRS.1374 |  | Failed to create a DR site server of such specifications on a DeH. | Failed to create a DR site server of such specifications on a DeH |
| SDRS.1375 |  | Failed to create a DR site server on the DeH because the production site server belongs to an ECS group. | Failed to create a DR site server on the DeH because the production site server belongs to an ECS group |
| SDRS.1376 |  | Failed to modify the specifications because the servers of the protected instance are billed in yearly/monthly mode. | Failed to modify the specifications because the servers of the protected instance are billed in yearly/monthly mode |
| SDRS.1377 |  | Failed to modify the specifications because the protected instance does not have a replication pair containing system disks attached. | Failed to modify the specifications because the protected instance does not have a replication pair containing system disks attached |
| SDRS.1378 |  | Failed to modify the specifications of the production site server to the current ones. | Failed to modify the specifications of the production site server to the current ones |
| SDRS.1379 |  | Failed to modify the specifications of the DR site server to the current ones. | Failed to modify the specifications of the DR site server to the current ones |
| SDRS.1380 |  | primary_subnet_id must be specified when primary_ip_address is specified. | primary_subnet_id must be specified when primary_ip_address is specified |
| SDRS.1381 |  | The DSS storage pool ID does not exist. | DSS storage pool ID not exist |
| SDRS.1382 |  | The DR site does not support DSS. | DR site not support DSS |
| SDRS.1383 |  | The DSS storage pool AZ and the DR site AZ of the protection group are different. | DSS storage pool AZ and the DR site AZ of the protection group are different |
| SDRS.1384 |  | The DSS storage pool is being deployed and cannot be used. | DSS storage pool is being deployed and cannot be used |
| SDRS.1385 |  | The capacity of the DSS storage pool is insufficient. | Insufficient capacity of the DSS storage pool |
| SDRS.1386 |  | The storage type of the DSS storage pool is different from the disk type of the production site. | Storage type of the DSS storage pool is different from the disk type of the production site |
| SDRS.1408 |  | A server with the shared disk attached is not in the server list for which the protected instances are to be protected. | Check the attachment information of the shared disk and ensure that all the servers with the shared disk attached are in the creation list. |
| SDRS.1409 |  | A protected instance with the shared replication pair attached is not in the deletion list. | Check the attachment information of the replication pair and ensure that all the protected instances with the shared replication pair attached are in the deletion list. |
| SDRS.1601 |  | The replication pair status is not available. | Perform this operation in the correct state and be clear about the operation constraints. |
| SDRS.1603 |  | The replication pair has been attached or the device name has been used. | Use an available replication pair or device name. |
| SDRS.1604 |  | The replication pair is not attached. | Check whether the replication pair has been attached and be clear about the operation constraints. |
| SDRS.1605 |  | The replication pair has been attached to a protected instance. | Check whether the replication pair has been attached and be clear about the operation constraints. |
| SDRS.1606 |  | The replication pair failed to be created and its status is error. | Contact the customer service to obtain technical support. |
| SDRS.1607 |  | The replication pair failed to be deleted and its status is error_deleting. | Contact the customer service to obtain technical support. |
| SDRS.1608 |  | The replication pair is not found. | Use an available replication pair. |
| SDRS.1609 |  | Failed to create the replication pair. | Try again. If the fault persists, contact the customer service to obtain technical support. |
| SDRS.1610 |  | Failed to update the replication pair. | Try again. If the fault persists, contact the customer service to obtain technical support. |
| SDRS.1611 |  | The replication pair is not in the protection group. | Use an available protection group. |
| SDRS.1801 |  | The disk status is not available. | Perform this operation in the correct state and be clear about the operation constraints. |
| SDRS.1802 |  | The disk is an encrypted disk. | Check whether the disk is an encrypted disk. An encrypted disk cannot be used to create a replication pair. |
| SDRS.1803 |  | The disk is null. | Use a correct disk. |
| SDRS.1804 |  | The disk is not attached. | Check whether the disk is attached. |
| SDRS.1805 |  | The disk is not used for creating a replication pair. | Check whether the disk is used for creating a replication pair. |
| SDRS.1806 |  | The disk type does not allow the operation. | Check the disk type and ensure that you use a correct disk type. |
| SDRS.1807 |  | Disks failed to be attached to the server. | Try again. If the fault persists, contact the customer service to obtain technical support. |
| SDRS.1808 |  | Disks failed to be detached from the server. | Try again. If the fault persists, contact the customer service to obtain technical support. |
| SDRS.1809 |  | This operation is not allowed because the current production site of the replication pair is the DR site specified when the protection group is created. | Perform a failover or planned failover, and then try again. |
| SDRS.1810 |  | The current production site AZ of the disk is different from that of the protection group. | Select a disk with its production site AZ same as that of the protection group, and then try again. |
| SDRS.1811 |  | The disk has been used by a replication pair. | Select a disk not used by a replication pair, and then try again. |
| SDRS.1812 |  | Failed to create the disk. | Try again. If the fault persists, contact the customer service to obtain technical support. |
| SDRS.1813 |  | Failed to delete the disk. | Try again. If the fault persists, contact the customer service to obtain technical support. |
| SDRS.1814 |  | Disk sizes are different. | Try again. If the fault persists, contact the customer service to obtain technical support. |
| SDRS.1816 |  | The replication pair capacity cannot be expanded because the disk of the replication pair is not in the available state. | If the replication pair has been attached to a protected instance, detach the replication pair from the protected instance first. If the problem persists, contact the customer service to obtain technical support. |
| SDRS.1817 |  | The replication pair capacity cannot be expanded because the disk of the replication pair is not in the available or in-use state. | Try again. If the fault persists, contact the customer service to obtain technical support. |
| SDRS.1818 |  | The replication pair capacity cannot be expanded because the shared disk of the replication pair is not in the available state. | If the replication pair has been attached to a protected instance, detach the replication pair from the protected instance first. If the problem persists, contact the customer service to obtain technical support. |
| SDRS.1819 |  | The replication pair capacity cannot be expanded because the billing mode for the disks of the replication pair is yearly/monthly. | Delete the replication pair, expand the capacity of the production site disk, and then use the disk to create a replication pair. |
| SDRS.1820 |  | Failed to expand the capacity of the replication pair. | Try again. If the fault persists, contact the customer service to obtain technical support. |
| SDRS.1821 |  | Failed to attach the replication pair to a protected instance. | Try again. If the fault persists, contact the customer service to obtain technical support. |
| SDRS.1822 |  | Failed to detach the replication pair from a protected instance. | Try again. If the fault persists, contact the customer service to obtain technical support. |
| SDRS.1823 |  | This operation is not allowed due to a system error. | Try to perform a failover or contact the customer service. |
| SDRS.1824 |  | This operation is not allowed due to a system error. | Contact the customer service. |
| SDRS.1825 |  | The disk is already used in a DR drill. | Use a correct disk. |
| SDRS.1826 |  | The number of replication pairs that are not attached to any protected instances reaches the upper limit. | Delete a replication pair that is not attached to any protected instance or attach it to protected instance, and then create a replication pair. If the fault persists, contact the customer service to obtain technical support. |
| SDRS.1827 |  | The billing mode of the disk in the replication pair is yearly/monthly. Therefore, the DR site disk cannot be deleted when you delete the replication pair. | If the billing mode of the DR site disk in the replication pair is yearly/monthly, do not delete the DR site disk when you delete the replication pair. If the fault persists, contact the customer service to obtain technical support. |
| SDRS.1828 |  | Failed to delete the DR site disk in the replication pair because the current account is frozen. | Do not select Delete DR site disk, or wait till your account is unfrozen and then perform the operation. |
| SDRS.1830 |  | This operation is not allowed because replication pairs in this protection group are synchronizing data. | Wait till the synchronization of all replication pairs in the protection group is complete and then perform the operation. |
| SDRS.1831 |  | The disk is locked. | Check whether the disk is locked. If yes, wait till the disk is unlocked and then perform the operation. |
| SDRS.1832 |  | Failed to expand the capacity because a disk in the replication pair is locked. | Check whether the disk is locked. If yes, wait till the disk is unlocked and then perform the operation. |
| SDRS.1900 |  | The DR drill ID is invalid. | Use a valid DR drill ID. |
| SDRS.1901 |  | The DR drill ID is null or empty. | Use a valid DR drill ID. |
| SDRS.1902 |  | The DR drill is not found. | Use a correct DR drill. |
| SDRS.1907 |  | The drill VPC conflicts with the VPC of the protection group. | Use a correct DR VPC. |
| SDRS.1908 |  | The drill VPC does not have a subnet. | Use a correct VPC or create a subnet same as that in the VPC of the protection group. If the fault persists, contact the customer service to obtain technical support. |
| SDRS.1909 |  | The drill VPC does not have the CIDR block. | Ensure that the drill VPC has the same CIDR block with the VPC of the protection group. If the fault persists, contact the customer service to obtain technical support. |
| SDRS.1910 |  | The IP addresses in the drill VPC conflict. | Contact the customer service to obtain technical support. |
| SDRS.1911 |  | The NIC is null or empty. | Contact the customer service to obtain technical support. |
| SDRS.1913 |  | The DR drill cannot be deleted in the current state. | Perform this operation in the correct state and be clear about the operation constraints. |
| SDRS.1921 |  | The drill VPC is already used for creating a DR drill. | Use another available drill VPC. |
| SDRS.1922 |  | Failed to create the DR drill. | Try again. If the fault persists, contact the customer service to obtain technical support. |
| SDRS.1923 |  | Failed to delete the DR drill. | Try again. If the fault persists, contact the customer service to obtain technical support. |
| SDRS.1924 |  | The DR site VPC does not have a subnet. | Contact the customer service to obtain technical support. |
| SDRS.1925 |  | Failed to create the drill VPC. | Try again. If the fault persists, contact the customer service to obtain technical support. |
| SDRS.1926 |  | Failed to create the subnet in the drill VPC. | Try again. If the fault persists, contact the customer service to obtain technical support. |
| SDRS.1927 |  | Failed to delete the subnet in the drill VPC. | Try again. If the fault persists, contact the customer service to obtain technical support. |
| SDRS.1928 |  | Failed to find the VPC. | Contact the customer service to obtain technical support. |
| SDRS.1929 |  | The VPC quota is insufficient. | Delete unused VPCs or contact the customer service to obtain technical support to modify the VPC quota. |
| SDRS.1930 |  | The subnet quota is insufficient. | Delete unused subnets or contact the customer service to obtain technical support to modify the subnet quota. |
| SDRS.2201 |  | action can be set only to create or delete. | action only create or delete |
| SDRS.2202 |  | The tag list is empty. | Empty tag list |
| SDRS.2203 |  | The number of tags exceeds the upper limit. | Number of tags exceeds the upper limit |
| SDRS.2204 |  | The tag key is invalid. | Invalid tag key |
| SDRS.2205 |  | The tag key is blank or an empty string. | Tag key is blank or an empty string |
| SDRS.2207 |  | The tag value is invalid. | Invalid tag value |
| SDRS.2208 |  | The tag value is null. | Null tag value |
| SDRS.2209 |  | The tag parameter contains duplicate keys. | Tag parameter contains duplicate keys |
| SDRS.2210 |  | action can be set to only filter or count. | action can be set to only filter or count |
| SDRS.2211 |  | limit and offset are not supported when action is set to count. | limit and offset are not supported when action is set to count |
| SDRS.2212 |  | The matches parameter is empty. | Empty matches parameter |
| SDRS.2213 |  | The key in the matches parameter is empty. | Empty key in the matches parameter |
| SDRS.2214 |  | The key in the matches parameter is invalid. | Invalid key in the matches parameter |
| SDRS.2215 |  | The keys in the matches parameter are duplicate. | Duplicate keys in the matches parameter |
| SDRS.2216 |  | The matches value is null. | Null value in the matches parameter |
| SDRS.2217 |  | The value in the matches parameter is invalid. | Invalid value in the matches parameter |
| SDRS.2218 |  | The number of values exceeds the upper limit. | Number of values exceeds the upper limit |
| SDRS.2219 |  | The value list of the same key has duplicate values. | Value list of the same key has duplicate values |
| SDRS.2220 |  | The minimum and maximum values of limit are 1 and 1000 respectively. | Minimum and maximum values of limit are 1 and 1000 respectively |
| SDRS.2221 |  | Tags cannot be added to the protected instance in the current protected instance state | Tag adding not allowed in the current protected instance state |
| SDRS.2222 |  | Tags cannot be deleted from the protected instance in the current state. | Tag deleting not allowed in the current protected instance state |
| SDRS.2206 |  | The specified tag key is not found. | Specified tag key is not found |
| SDRS.0006 |  | Failed to obtain the token for the tenant. | Check the user permission. |
| SDRS.0007 |  | Failed to upgrade the permission. | Check whether the administrator account is used to upgrade the permission and whether the account is locked. |
| SDRS.0008 |  | Network connection timed out. | Try again. If the retry fails, check the network status. If the network is normal, contact the customer service to obtain technical support. |
| SDRS.0009 |  | The user does not have the permission to perform the operation. | Check whether the user permission is limited. |
| SDRS.0010 |  | Data error. | Contact the customer service to obtain technical support. |
| SDRS.0011 |  | Client error. | Contact the customer service to obtain technical support. |
| SDRS.0012 |  | The configuration is incorrect. | Contact the customer service to obtain technical support. |
| SDRS.0013 |  | Internal error. | Contact the customer service to obtain technical support. |
| SDRS.0014 |  | The result of decoding the tenant token is null. | Use a correct token. |
| SDRS.0015 |  | The domain ID decoded from the tenant token is null or empty. | Use a correct token. |
| SDRS.0016 |  | The domain name decoded from the tenant token is null or empty. | Use a correct token. |
| SDRS.0401 |  | The number of subjobs is incorrect. | Contact the customer service to obtain technical support. |
| SDRS.0402 |  | An error occurred when submitting the subjob again. | Contact the customer service to obtain technical support. |
| SDRS.0403 |  | An error occurred when querying the job context. | Contact the customer service to obtain technical support. |
| SDRS.0404 |  | Failed to submit the job. | Contact the customer service to obtain technical support. |
| SDRS.0405 |  | Failed to execute the job. | Contact the customer service to obtain technical support. |
| SDRS.0406 |  | Failed to execute the subjob. | Contact the customer service to obtain technical support. |
| SDRS.0407 |  | Failed to roll back the job. | Contact the customer service to obtain technical support. |
| SDRS.0408 |  | The job is null. | Contact the customer service to obtain technical support. |
| SDRS.1011 |  | Failed to query the active-active domain. | Try again. If the fault persists, contact the customer service to obtain technical support. |
| SDRS.1014 |  | Failed to create the protection group. | Contact the customer service to obtain technical support. |
| SDRS.1016 |  | Failed to delete the protection group. | Contact the customer service to obtain technical support. |
| SDRS.1904 |  | The snapshot is not found. | Use a correct snapshot. |
| SDRS.1905 |  | Failed to create a volume using the snapshot. | Contact the customer service to obtain technical support. |
| SDRS.1906 |  | Failed to delete the snapshot. | Contact the customer service to obtain technical support. |
| SDRS.1912 |  | Failed to create the drill NIC. | Contact the customer service to obtain technical support. |
| SDRS.1914 |  | The drill server record is not found. | Contact the customer service to obtain technical support. |
| SDRS.1915 |  | The drill storage record is not found. | Contact the customer service to obtain technical support. |
| SDRS.1916 |  | The snapshot ID is invalid. | Contact the customer service to obtain technical support. |
| SDRS.1917 |  | The drill NIC record is not found. | Contact the customer service to obtain technical support. |
| SDRS.1918 |  | Failed to delete the drill NIC. | Contact the customer service to obtain technical support. |
| SDRS.1919 |  | Failed to query the attachment information of the drill server. | Contact the customer service to obtain technical support. |
| SDRS.1920 |  | The attachment information of the replication pair for creating the DR drill is null. | Contact the customer service to obtain technical support. |

