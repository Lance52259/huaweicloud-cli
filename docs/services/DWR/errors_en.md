# DWR (DWR) Error Codes

This file is the model error code table for all operations of the service DWR. The "Common Error Codes" section of each operation document references this file.

| Error Code | HTTP Status | Description | Solution |
| --- | --- | --- | --- |
| OEFTrigger.1003 | 400 |  |  |
| OEFTrigger.1004 | 400 |  |  |
| OEFTrigger.1005 | 400 |  |  |
| OEFTrigger.1007 | 400 |  |  |
| OEFTrigger.1008 | 400 |  |  |
| OEFTrigger.1009 | 400 |  |  |
| SYS.0030 | 400 |  |  |
| Workflow.0003 | 400 |  |  |
| Workflow.0004 | 400 |  |  |
| Workflow.0005 | 400 |  |  |
| Workflow.0006 | 400 |  |  |
| Workflow.0007 | 400 |  |  |
| Workflow.0008 | 400 |  |  |
| Workflow.0009 | 400 |  |  |
| Workflow.0012 | 400 |  |  |
| Workflow.0013 | 400 |  |  |
| Workflow.0015 | 400 |  |  |
| Workflow.0016 | 400 |  |  |
| Workflow.0017 | 400 |  |  |
| Workflow.0018 | 400 |  |  |
| Workflow.0020 | 400 |  |  |
| Workflow.0021 | 400 |  |  |
| Workflow.0022 | 400 |  |  |
| Workflow.0023 | 400 |  |  |
| Workflow.0025 | 400 |  |  |
| Workflow.0030 | 400 |  |  |
| Workflow.client.001 | 400 |  |  |
| Workflow.client.002 | 400 |  |  |
| Workflow.client.007 | 400 |  |  |
| Workflow.0029 | 401 |  |  |
| Workflow.client.008 | 401 |  |  |
| OEFTrigger.1002 | 404 |  |  |
| Workflow.0010 | 404 |  |  |
| Workflow.0019 | 404 |  |  |
| Workflow.0026 | 404 |  |  |
| Workflow.0027 | 404 |  |  |
| Workflow.0011 | 409 |  |  |
| Workflow.0024 | 409 |  |  |
| OEFTrigger.1001 | 500 |  |  |
| OEFTrigger.1006 | 500 |  |  |
| OEFTrigger.1010 | 500 |  |  |
| SYS.0031 | 500 |  |  |
| SYS.0032 | 500 |  |  |
| SYS.0033 | 500 |  |  |
| SYS.0034 | 500 |  |  |
| SYS.0035 | 500 |  |  |
| Workflow.0028 | 500 |  |  |
| Workflow.1006 | 500 |  |  |
| Workflow.client.004 | 500 |  |  |
| Workflow.client.006 | 500 |  |  |
| ITS.0001 | 400 |  | use correct image processing parameters |
| ITS.0002 | 400 |  | please use the image processing type |
| ITS.0003 | 400 |  | use valid image processing parameters |
| ITS.0004 | 400 |  | use a valid original image format |
| LMS.00006001 | 400 | Access denied, incorrect signature or header format | Check the correctness of the signature |
| LMS.00006002 | 400 | Request URL error | Check the URI |
| LMS.00006003 | 400 | Insufficient permissions | Check the permissions |
| LMS.10001001 | 400 | The request header is incorrect | Modify the request according to the error message body returned |
| LMS.10001002 | 400 | The user does not have access rights | Confirm user permissions |
| LMS.10001003 | 400 | The number of service instances created by the tenant exceeds the upper limit | Delete unused instances and recreate |
| LMS.10001004 | 400 | The instance name does not meet the naming requirements | Modify the name according to the specifications in the document |
| LMS.10001005 | 400 | An instance with the same name has already been created. Creation of instances with the same name is not allowed | Change the instance name and then create it |
| LMS.10001006 | 400 | The selected Flavor does not meet the requirements | Select a valid flavor |
| LMS.10001007 | 400 | The selected resource has been exhausted | Select other Flavor resources |
| LMS.10001008 | 400 | The instance does not exist | To use the instance name, you need to ensure that the instance exists |
| LMS.10001009 | 400 | The job does not exist | Use an existing job name |
| LMS.10001010 | 400 | Invalid capacity value | Set a valid storage capacity value |
| LMS.10001011 | 400 | The instance has already been created by someone else | Change the instance name and then create it |
| LMS.10001012 | 400 | Invalid json body | Modify according to the prompt in the returned error message body |
| LMS.10001013 | 400 | The instance is being created. Creation is not allowed again | Wait until the instance is created before creating again |
| LMS.10001014 | 400 | Failed to create the instance | Check the cause and contact onCall |
| LMS.10001015 | 400 | Collection exists under the instance. Deleting the instance is not allowed | First delete the Collection under the instance, then delete the instance |
| LMS.10001016 | 400 | Cannot find the tenant | Modify the tenant ID and retry |
| LMS.00001001 | 500 | Invalid request parameter | Make modifications based on the error messages returned |
| LMS.00001002 | 500 | Invalid request parameter format | Check JSON format |
| LMS.00001003 | 500 | Missing required parameters | Refer to the API documentation and provide the required parameters |
| LMS.00001004 | 500 | The primary key is not of type int or string | Check the primary key data type; it must be either int or string |
| LMS.00001024 | 500 | Invalid request | contact onCall |
| LMS.00002001 | 500 | Store not found | Create a store instance |
| LMS.00002002 | 500 | Collection or Store not found | Check the store or collection name and enter the correct name |
| LMS.00002003 | 500 | collection not loaded | Execute the command to load the collection |
| LMS.00002004 | 500 | collection not fully loaded | Wait for the collection to finish loading |
| LMS.00002005 | 500 | Store already exists | Change the store name |
| LMS.00002006 | 500 | Illegal collection schema | Refer to the API documentation and provide the correct schema |
| LMS.00002007 | 500 | Collection already exists | Change the collection name |
| LMS.00003001 | 500 | Index not found | create index |
| LMS.00003002 | 500 | Index type not supported | Refer to the documentation and provide the supported index types |
| LMS.00003003 | 500 | Index duplicates | Select the columns without an index and create the index again |
| LMS.00003004 | 500 | Illegal nlist | Refer to the nlist value range in the documentation and re-enter the nlist value |
| LMS.00003005 | 500 | Illegal metric type | Refer to the metric type value range in the documentation and re-enter the metric type value |
| LMS.00004008 | 500 | Fail to deal the insert data | contact onCall |
| LMS.00004009 | 500 | Fail to deal the delete data | contact onCall |
| LMS.00004014 | 500 | Vector dimension mismatch | Check the dimension values of the vector column |
| LMS.00004015 | 500 | Invalid filter expression | Correct the filter expression |
| LMS.00004016 | 500 | Fail to deal the upsert data | contact onCall |
| LMS.00004017 | 500 | Fail to parse search result | contact onCall |
| LMS.10000001 | 500 | Service is unavailable | contact onCall |

