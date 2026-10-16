# CCI (CCI) Error Codes

This file is the model error code table for all operations of the service CCI. The "Common Error Codes" section of each operation document references this file.

| Error Code | HTTP Status | Description | Solution |
| --- | --- | --- | --- |
| CCI.01.400101 | 400 | Request failed. The request body is invalid. | Check the request body based on the API document. |
| CCI.01.400102 | 400 | Failed to query namespace details. The namespace to be queried is not specified. | Specify the namespace to be queried and try again. |
| CCI.01.400103 | 400 | Failed to create the network. The request header does not contain the X-User-Token. | Ensure that the request header contains the X-User-Token. |
| CCI.01.400104 | 400 | The maximum of IAM agencies has reached. Submit a service ticket to increase your quota. | Submit a service ticket to increase your quota. |
| CCI.01.400105 | 400 | The namespace name must be specified using fieldSelector, for example, fieldSelector=metadata.name=namespaceName. | Specify the namespace name with fieldSelector. |
| CCI.01.400106 | 400 | The request body for importing the volume is invalid. | Check the request body based on the volume import API document. |
| CCI.01.400107 | 400 | Invalid enterprise project ID. | Modify the enterprise project ID and try again. |
| CCI.01.400201 | 400 | Invalid subnet CIDR block. The subnet CIDR block cannot overlap with other subnets in the VPC. | Modify the subnet CIDR block to ensure that it does not overlap with other subnets. |
| CCI.01.400202 | 400 | Failed to create the network. The Annotation field of the request body does not contain project_id. | Modify the Annotation field to ensure that it contains project_id and try again. |
| CCI.01.400301 | 400 | Invalid storage class. Supported storage classes are NFS, OBS, and BS. | Modify the storage type parameter and try again. |
| CCI.01.400302 | 400 | Invalid storage volume ID format. The ID can contain only letters, digits, and underscores (_) and must start and end with a digit or a letter. | Change the storage volume ID and try again. |
| CCI.01.400303 | 400 | Invalid length of the storage volume ID. The ID can contain a maximum of 64 characters. | Change the storage volume ID and try again. |
| CCI.01.400304 | 400 | Failed to release the storage volume. The delete_volume field is invalid. | Modify the delete_volume field and try again. |
| CCI.01.400305 | 400 | Failed to import the storage volume. The storage volume status is abnormal. | Contact technical support to rectify the storage volume fault and try again. |
| CCI.01.400306 | 400 | Failed to import the storage volume. The storage volume does not exist. | Ensure that the storage volume to be imported exists and try again. |
| CCI.01.400307 | 400 | Failed to import the storage volume. The storage class of the specified NFS storage is not supported. Only storageclass nfs-rw is supported. | Import nfs-rw. |
| CCI.01.400308 | 400 | Failed to import the storage volume. The storage specifications are not supported. Supported specifications are SAS, SSD, and SATA. | Import a storage volume of supported storage format, for example, SAS, SSD, and SATA. |
| CCI.01.400309 | 400 | Failed to import the storage volume. The current volume has been imported. | Check whether the current volume has been imported. |
| CCI.01.400401 | 400 | Invalid billing request body. The billing status is not supported. | Change it to a supported status. |
| CCI.01.400402 | 400 | Invalid billing request body. The billing resource type is not supported. | Change it to a supported resource type. |
| CCI.01.400403 | 400 | Invalid billing request body. The operations on internal users are not supported. | Change the user to a non-internal user. |
| CCI.01.400404 | 400 | Invalid billing request body. The resourceinfos does not match scene. | Change it to a supported scene field. |
| CCI.02.400101 | 400 | Failed to create the namespace. The request body is incorrect. | Rectify the request body error based on the API document. |
| CCI.02.400102 | 400 | Failed to obtain the tenant name. The tenant is not in the whitelist. | Obtain a tenant in the whitelist. |
| CCI.02.400103 | 400 | The request contains an incorrect text type. | Specify a correct text type. |
| CCI.02.400104 | 400 | Failed to create the quota. The request body is incorrect. | Specify a correct request body. |
| CCI.02.400105 | 400 | Failed to update the quota. | Contact technical support. |
| CCI.02.400106 | 400 | Failed to create the namespace. The namespace quota is insufficient. | Contact technical support. |
| CCI.02.400107 | 400 | Failed to delete the namespace. The namespace is empty and cannot be deleted. | Ensure that the namespace to be deleted is not empty. |
| CCI.02.400108 | 400 | Failed to query flavor information by name. The Name field is empty. | Enter a correct value for the Name field. |
| CCI.02.400109 | 400 | Failed to create the namespace. The Name field is invalid. | Enter a correct value for the Name field. |
| CCI.02.400110 | 400 | Failed to create the namespace. The Flavor field is invalid. | Enter a correct value for the Flavor field. |
| CCI.02.400111 | 400 | Failed to create the namespace. The Flavor field is empty. | Enter a correct value for the Flavor field. |
| CCI.02.400112 | 400 | Failed to create the namespace. The Domain ID field is empty. | Enter a correct value for the DomainID field. |
| CCI.02.400113 | 400 | Failed to create the namespace. The Project ID field is empty. | Enter a correct value for the ProjectID field. |
| CCI.02.400114 | 400 | Failed to query the namespace. The Project ID field is empty. | Enter a correct value for the ProjectID field. |
| CCI.02.400116 | 400 | Failed to create the namespace. The cluster resource is insufficient. Try again later. | Contact technical support. |
| CCI.02.400117 | 400 | Failed to query the namespace. The pagination parameter is invalid. | Enter a correct pagination parameter. |
| CCI.02.400118 | 400 | Failed to create the namespace. The Enterprise Project ID field is empty. | Enter a correct enterprise project ID. |
| CCI.02.400119 | 400 | Failed to create the namespace. Enterprise projects are not supported. | Contact technical support. |
| CCI.02.400120 | 400 | Failed to migrate the namespace. The parameter for on-demand elastic scheduling of resources is invalid. | Set a valid parameter. |
| CCI.02.400121 | 400 | Failed to migrate the namespace. There are no available dedicated nodes in the namespace. | Contact customer service to purchase a dedicated node. |
| CCI.02.400122 | 400 | Failed to migrate the namespace. The namespace status is abnormal. | Restore the namespace to the normal status and try again. |
| CCI.03.400001 | 400 | The request does not carry a token. | Enter a valid token in the request body. |
| CCI.03.400101 | 400 | Request failed. The request body is invalid. | Enter a valid request body. |
| CCI.03.400102 | 400 | Request failed. Failed to parse the request body in JSON format. | Enter a valid order request. |
| CCI.03.400103 | 400 | Request failed. The token does not contain the user information. | Enter a valid token. |
| CCI.03.400104 | 400 | Request failed. The POC package is invalid. | Purchase a valid package. |
| CCI.03.400105 | 400 | Request failed. The package information is not specified. | Enter a valid order request. |
| CCI.03.400106 | 400 | Request failed. You do not have permission to purchase the package. | Contact customer service to apply for the purchase permission. |
| CCI.03.400107 | 400 | Request failed. The number of packages you purchased has reached the maximum allowed limit. | Purchase again after the current package is used up. |
| CCI.03.400108 | 400 | Request failed. The number of packages you purchased in the specified period has reached the maximum allowed limit. | Purchase again in the next period. |
| CCI.03.400109 | 400 | Request failed. The remaining resources in the package are insufficient. | Increase the package quota or reduce the purchase quantity. |
| CCI.03.400110 | 400 | Request failed. The promotion package is invalid. | Purchase a valid package. |
| CCI.03.400111 | 400 | Request failed. The promotion package ID is empty or exceeds the maximum length. | Enter a valid promotion activity ID. |
| CCI.04.400104 | 400 | Request failed because the chart version is invalid. The version can contain a maximum of 64 characters and must comply with the SemVer specification, for example, 1.0.0, 1.0.0-alpha, and 1.0.0-alpha+001. | Specify a chart version that meets the version format requirements. |
| CCI.04.400105 | 400 | The chart ID cannot be left blank. | Enter a correct chart ID. |
| CCI.04.400111 | 400 | Request failed. This request supports only add-on charts. | Specify an add-on chart. |
| CCI.04.400112 | 400 | Request failed. The chart ID cannot contain more than 64 characters. | Enter a correct chart ID. |
| CCI.04.400113 | 400 | Request failed. The chart ID format is invalid. | Enter a correct chart ID. |
| CCI.04.400118 | 400 | Request failed. The chart format is incorrect. The file name extension must be .tgz and the size cannot exceed 2 MB. | Specify a chart file with the .tgz extension and less than 2 MB. |
| CCI.04.400119 | 400 | Request failed. The chart is empty. | Specify a chart that is not empty. |
| CCI.04.400121 | 400 | The chart package format is invalid. The chart package name and version must be the same as those described in the chart. | Specify a chart package whose name and version are the same as those in the chart. |
| CCI.04.400126 | 400 | Request failed. The add-on version is not specified. | Specify an add-on version. |
| CCI.04.400131 | 400 | Failed to delete the readme file. The language of the request parameters is not supported. Supported languages are Chinese and English. | Ensure that the language of the readme file is English. |
| CCI.04.400201 | 400 | Request failed. The release name cannot be left blank. | Enter a correct release name. |
| CCI.04.400202 | 400 | Request failed. The release name cannot contain more than 24 characters. | Enter a correct release name. |
| CCI.04.400203 | 400 | Request failed. The release name format is invalid. The release name can contain only letters, digits, and underscores (_) and must start with a letter and end with a letter or digit. | Enter a correct release name. |
| CCI.04.400214 | 400 | Failed to update the release because the requested action is invalid. Supported actions are upgrade and rollback. | Change the requested action to upgrade or rollback. |
| CCI.04.400218 | 400 | Request failed. Invalid release version. | Enter a correct version. |
| CCI.04.400302 | 400 | Request failed. Invalid request body. | Specify a correct request body format. |
| CCI.04.400304 | 400 | Request failed. The chart package size exceeds 2 MB. | Ensure that the size of the chart package is less than 2 MB. |
| CCI.04.400306 | 400 | An error occurred when verifying the chart package. Check whether the format of the YAML files in the package is correct. | Check whether the format of the YAML files in the package is correct. |
| CCI.01.403009 | 403 | your account is in arrears, please recharge | Top up the account. |
| CCI.01.403010 | 403 | your account has been frozen, please contact customer service | Submit a service ticket to contact customer service. |
| CCI.01.403014 | 403 | your account has been restricted, please contact customer service | Submit a service ticket to contact customer service. |
| CCI.01.403101 | 403 | Request failed. You have not applied for the GPU OBT. | Apply for the GPU OBT. |
| CCI.01.403102 | 403 | Request failed. You have not applied for the OBS OBT. | Apply for the OBS OBT. |
| CCI.01.403103 | 403 | Authentication failed. The domain in the token does not match the requested domain. | Ensure that the domain in the token matches that in the request. |
| CCI.01.403104 | 403 | Authentication failed. You do not have permission to perform this operation. | Check whether you have the permission. |
| CCI.01.403105 | 403 | Failed to create the namespace. You do not have permission on cci:namespace:create. | Apply for the namespace create permission from the administrator. |
| CCI.01.403106 | 403 | Failed to delete the namespace. You do not have permission on cci:namespace:delete. | Apply for the namespace delete permission from the administrator. |
| CCI.01.403107 | 403 | Failed to update the namespace. You do not have permission on cci:namespace:update. | Apply for the namespace update permission from the administrator. |
| CCI.01.403108 | 403 | Failed to obtain the namespace details. You do not have permission on cci:namespace:get. | Apply for the namespace get permission from the administrator. |
| CCI.01.403109 | 403 | Failed to obtain the namespace list. You do not have permission on cci:namespace:list. | Apply for the namespace list permission from the administrator. |
| CCI.01.403110 | 403 | Failed to create the resource. You do not have permission on cci:namespaceSubResource:create. | Apply for the namespaceSubResource create permission from the administrator. |
| CCI.01.403111 | 403 | Failed to delete the resource. You do not have permission on cci:namespaceSubResource:delete. | Apply for the namespaceSubResource delete permission from the administrator. |
| CCI.01.403112 | 403 | Failed to update the resource. You do not have permission on cci:namespaceSubResource:update. | Apply for the namespaceSubResource update permission from the administrator. |
| CCI.01.403113 | 403 | Failed to obtain the resource details. You do not have permission on cci:namespaceSubResource:get. | Apply for the namespaceSubResource get permission from the administrator. |
| CCI.01.403114 | 403 | Failed to obtain the resource list. You do not have permission on cci:namespaceSubResource:list. | Apply for the namespaceSubResource list permission from the administrator. |
| CCI.01.403122 | 403 | Request failed. You have not authorized the CCI service. | Log in to the CCI console, select the corresponding region, and click Agree in Service Authorization to authorize CCI to create an agency. |
| CCI.04.403112 | 403 | Failed to update the chart. The chart version and name must be the same as those in the original chart. | Ensure that the chart version and name are the same as those in the original chart. |
| CCI.04.403124 | 403 | Failed to download the chart. Official charts cannot be downloaded. | Contact technical support. |
| CCI.04.403125 | 403 | Failed to delete the chart. The chart is in use. | Contact technical support. |
| CCI.04.403126 | 403 | The selected chart version has expired. Select a later version. | Select a later version. |
| CCI.04.403129 | 403 | Operation failed. The chart associated with the readme.md file is not an add-on chart. | Associate it with an add-on chart. |
| CCI.04.403130 | 403 | Request failed. You cannot operate the charts of other users. | Do not operate the charts of other users. |
| CCI.04.403131 | 403 | Update failed. Only releases in the Installed or Failed status can be updated. | Contact technical support. |
| CCI.02.404101 | 404 | Failed to query flavor information. The requested flavor does not exist. | Query the correct flavor. |
| CCI.02.404102 | 404 | Failed to query resource quota information. The requested resource quota does not exist. | Query the correct resource quota. |
| CCI.02.404103 | 404 | Failed to query quota information. The requested quota does not exist. | Query the correct resource quota. |
| CCI.04.404204 | 404 | Request failed. The release to be queried does not exist. | Query the correct application. |
| CCI.02.409101 | 409 | Failed to create the namespace. The namespace already exists. | Change the namespace name and try again. |
| CCI.02.409102 | 409 | Failed to migrate the namespace. The namespace has been migrated to the dedicated node. | Select a non-dedicated namespace. |
| CCI.04.409112 | 409 | Failed to upload the chart. The chart name already exists. | Change the chart name and try again. |
| CCI.04.409123 | 409 | Failed to upload the chart. The chart name conflicts with an official chart name. | Change the chart name and try again. |
| CCI.04.409213 | 409 | Failed to create the release. The release name already exists. | Change the release name and try again. |
| CCI.01.500101 | 500 | Failed to query the cluster address by namespace. | Contact technical support. |
| CCI.03.500001 | 500 | Internal server error. | Contact customer service or try again later. |
| CCI.03.500002 | 500 | Database request error. | Contact customer service or try again later. |
| CCI.03.500101 | 500 | An error occurred when converting the response in JSON format. | Contact customer service or try again later. |
| CCI.03.500102 | 500 | An error occurred when interacting with CSB. | Contact customer service or try again later. |

