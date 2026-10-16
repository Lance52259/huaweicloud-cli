# KooPhone (KooPhone) Error Codes

This file is the model error code table for all operations of the service KooPhone. The "Common Error Codes" section of each operation document references this file.

| Error Code | HTTP Status | Description | Solution |
| --- | --- | --- | --- |
| KOOPHONE.API.0000 |  | The actual requested tenant does not exist. | Check if tenants exist. |
| KOOPHONE.API.0001 |  | No request header parameter x-tenant-id passed. | Check the request header parameter x-tenant-id |
| KOOPHONE.API.0002 |  | No request header parameter x-request-id passed. | Check the request header x-request-id |
| KOOPHONE.API.0004 |  | The project ID in the requested parameters does not actually exist. | Check if the project exists. |
| KOOPHONE.API.0005 |  | No specific parameters were passed for the request header. | Please check the request header. |
| KOOPHONE.API.1004 |  | Not yet subscribed to this service. | Please subscribe to the service first. |
| KOOPHONE.API.1012 |  | This instance does not exist under the tenant. | Please check if the instance belongs to a tenant. |
| KOOPHONE.API.2001 |  | There is no such cloud app available. | Please check if the cloud app exists. |
| KOOPHONE.API.2002 |  | This cloud app has not been authorized yet. | Please check if the cloud app is authorized. |
| KOOPHONE.API.2003 |  | No idle instance. | Please check if there are any idle instances. |
| KOOPHONE.API.2004 |  | The instance has been frozen. | Please unfreeze the instance first. |
| KOOPHONE.API.2005 |  | This instance is still in the process of recovery. | Please wait for instance recovery to complete. |
| KOOPHONE.API.2006 |  | This instance is still in the backup process. | Please wait for the instance backup to complete. |
| KOOPHONE.API.3002 |  | sku or region does not exist. | Please check if the sku or region is correct. |
| KOOPHONE.API.3003 |  | The common instance is missing the os version. | Please check if the common instance includes the os version. |
| KOOPHONE.API.3006 |  | If the period type in the request parameter is month, the range of period num should be between 1-9. | Please check if the period type and period num are accurate. |
| KOOPHONE.API.3007 |  | If the period type in the request parameter is year, the range of period num should be between 1-3. | Please check if the period type and period num are accurate. |
| KOOPHONE.API.4001 |  | This instance does not exist. | Please check if the instance exists. |
| KOOPHONE.API.40010 |  | Insufficient inventory of ordered instances. | Please check if the stock is sufficient. |
| KOOPHONE.API.9001 |  | Request redis and return a null value. | Please check the Redis return value. |
| KOOPHONE.API.0003 |  | The parameter x-request-id in the request header is invalid. | Please check if the request header 'x-request-id' is valid. |
| KOOPHONE.API.1000 |  | There is an error in the interface request parameters. Check if the request parameter type or range is consistent with the interface. | Check whether the request parameter type and range are defined by the interface. |
| KOOPHONE.API.1002 |  | The instance list to be operated on does not belong to the same region. Please modify the requested instances to the same region. | modify the request instance to the same region. |
| KOOPHONE.API.1005 |  | There is an error in the interface request parameters, as necessary encoding and network combinations are missing from the request parameters. | Please check if the request parameters include all required encoding and network combinations. |
| KOOPHONE.API.3001 |  | The sku parameters in the input instance do not match the band sku. | Please check if the input instance sku parameters match the band sku. |
| KOOPHONE.API.4999 |  | Invoking third api error. | Please check the third-party API. |
| KOOPHONE.API.5001 |  | The instance in the request parameter is an on-demand instance and cannot be deleted. | Please check if the deleted instance is an on-demand instance. |
| KOOPHONE.API.6000 |  | Invalid request parameter. | Please check if the request parameters are valid. |
| KOOPHONE.API.1001 |  | The tenant does not have the corresponding permissions for the instance and needs to check if the instance ID passed in the request is correct. | Check whether the instance ID passed in by the request is correct. |
| KOOPHONE.API.1003 |  | The current tenant is not authorized to use the API. Please contact us to add you to the whitelist. | Please contact us to add tenants to the whitelist and authorize them. |
| KOOPHONE.API.6001 |  | Token has expired, authentication failed. | Please verify your identity. |
| KOOPHONE.API.6002 |  | Token parsing failed. | Please check token parsing. |
| KOOPHONE.API.9000 |  | decrypt fail. | Please check if the decryption is correct. |
| KOOPHONE.API.9002 |  | Failed to obtain redis lock. | Please check to obtain redis lock. |
| KOOPHONE.API.9003 |  | invoke third api error. | Please check the third-party API. |
| KOOPHONE.API.9999 |  | unknown error. | Please contact the operator to check whether the system is normal. |
| KOOPHONE.API.3008 |  | fast_install in request param should be 0 or 1 | Check whether the request parameter fast_install is 0 or 1. |
| KOOPHONE.API.3009 |  | query phoneId error | Please check whether the interface for querying phoneId is abnormal. |
| KOOPHONE.API.62006 |  | The app size must be a number | Please check if the size of the app package is a number. |
| KOOPHONE.API.62015 |  | The size of the app package exceeds the limit of 2G | Please check whether the size of the app package exceeds the limit of 2G. |
| KOOPHONE.API.62016 |  | The total size of application packages uploaded by the tenant exceeds the total limit | Please check whether the total application package size uploaded by a single tenant exceeds 1T. |
| KOOPHONE.API.62017 |  | Download failed, please check the install_package_url | Please check whether the install_package_url in the request parameters is valid. |
| KOOPHONE.API.62019 |  | Install app failed | Please check whether the installation of the app was successful. |
| KOOPHONE.API.62010 |  | The cloud instance is abnormal | Please check whether the instance is normal. |
| KOOPHONE.API.62020 |  | Version Conflict | Please check if there is any version conflict. |
| KOOPHONE.API.62021 |  | not enough space | Please check whether the space of the instance to be installed is sufficient. |

