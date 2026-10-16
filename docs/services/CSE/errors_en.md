# CSE (CSE) Error Codes

This file is the model error code table for all operations of the service CSE. The "Common Error Codes" section of each operation document references this file.

| Error Code | HTTP Status | Description | Solution |
| --- | --- | --- | --- |
| SVCSTG.00400649 |  | Key/value length exceeds the upper limit. | The length of the key or value of the configuration item exceeds the specified limit. |
| SVCSTG.00400650 |  | Invalid configuration file. | The uploaded file does not comply with the specifications. |
| SVCSTG.00400651 |  | The file is empty or in an incorrect format.  | The uploaded file is empty or the format of the file content is incorrect. |
| SVCSTG.00400652 |  | Configuration item key/value is null or not a string. | The key or value of the configuration item does not meet the requirements. |
| SVCSTG.00400653 |  | Invalid label or body. | The body or query parameter label transferred during file download does not comply with specifications. |
| SVCSTG.00500400 |  |  |  |
| SVCSTG.00501104 |  |  |  |
| SVCSTG.00501105 |  |  |  |
| SVCSTG.00501111 |  |  |  |
| SVCSTG.00501112 |  |  |  |
| SVCSTG.00501117 |  |  |  |
| SVCSTG.00501133 |  |  |  |
| SVCSTG.00501134 |  |  |  |
| SVCSTG.00501149 |  |  |  |
| SVCSTG.00501152 |  |  |  |
| SVCSTG.00501153 |  |  |  |
| SVCSTG.00501201 |  |  |  |
| SVCSTG.00501202 |  |  |  |
| SVCSTG.00501203 |  |  |  |
| SVCSTG.00501116 |  |  |  |
| SVCSTG.00501103 |  | Empty or invalid billing mode | Input the billing mode parameter of the engine and check whether the user can create such an engine. |
| SVCSTG.00400100 |  | Invalid parameter. | Invalid parameter(s) |
| SVCSTG.00400106 |  | The record does not exist. | The record does not exist. |
| SVCSTG.00400107 |  | The record already exists | The record already exists |
| 404001 |  | The resource does not exist. | Enter valid search criteria. |
| 400024 |  | Insufficient permissions. | Use a proper account to perform operations. |
| 400002 |  | The service is unhealthy. | Try again later or contact technical support engineers. |
| 400025 |  | The port already exists. | Check whether the port is occupied by another instance. |
| 400022 |  | The rule does not exist. | This error code is usually generated for a query API, indicating that the rule does not exist. The service performs subsequent processing based on the returned value. |
| 400023 |  | Calling party dependency error. | This error code is usually generated in the debugging phase. You can delete the microservice information and register the microservice again. |
| 400100 |  | The quota is insufficient. | View My Quota and increase quota. |
| 400001 |  | Invalid parameter. | Correct the parameter format based on the error details. |
| 400020 |  | Blacklist and whitelist error. | Modify the parameter value based on the error message. |
| 400021 |  | The rule cannot be modified. | You can modify the microservice information only after changing the version number. |
| 500605 |  | Failed to connect to etcd of the configuration center. | Try again later or contact technical support engineers. |
| 500011 |  | No endpoint available. | Try again later or contact technical support. |
| 400019 |  | The rule already exists. | The rule is repeatedly created. Generally, this error can be ignored. |
| 400017 |  | The instance does not exist. | This error code is usually generated for a query API, indicating that the instance does not exist. The service performs subsequent processing based on the returned value. |
| 400018 |  | The tag does not exist. | This error code is usually generated for a query API, indicating that the tag does not exist. The service performs subsequent processing based on the returned value. |
| 400015 |  | The contract cannot be changed. | This parameter can be modified only when environment is set to development. |
| 401204 |  | No authorization header |  |
| 400016 |  | The contract does not exist. | This error code is usually generated for a query API, indicating that the contract does not exist. The service performs subsequent processing based on the returned value. |
| 403001 |  | Operation permission limited. | Use a proper account to perform operations. |
| 400013 |  | Service deployment error. | Try again later or contact technical support. |
| 401202 |  | Incorrect account name or password. | Enter the correct account ame and password. |
| SVCSTG.00300401 |  |  |  |
| 401201 |  | Request unauthorized |  |
| 400014 |  | No contract ID. | Ensure that request parameters contain a contract ID. |
| 400011 |  | No available backend instance. | Try again later or contact technical support engineers. |
| 400012 |  | The service does not exist. | Register the service first. |
| 400010 |  | The microservice already exists. | You do not need to register again. Change the version number if the microservice is of the new version. |
| 409001 |  | The resource already exists. | Do not create the same record. |
| SVCSTG.00300605 |  |  |  |
| 500003 |  | Internal unknown error. | Try again later or contact technical support. |
| 400026 |  | The microservice version does not exist. | This error code is usually generated for a query API, indicating that the version does not exist. The service performs subsequent processing based on the returned value. |
| 500101 |  | No quota. | Try again later or contact technical support engineers. |

