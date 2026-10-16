# ServiceStage (ServiceStage) Error Codes

This file is the model error code table for all operations of the service ServiceStage. The "Common Error Codes" section of each operation document references this file.

| Error Code | HTTP Status | Description | Solution |
| --- | --- | --- | --- |
| 400001 |  | Invalid parameter. | Correct the parameter format based on the error details. |
| 400010 |  | The microservice already exists. | You do not need to register again. Change the version number if the microservice is of the new version. |
| 400012 |  | The service does not exist. | Register the service first. |
| 400013 |  | Service deployment error. | Try again later or contact technical support. |
| 400014 |  | No contract ID. | Ensure that request parameters contain a contract ID. |
| 400015 |  | The contract cannot be changed. | This parameter can be modified only when environment is set to development. |
| 400016 |  | The contract does not exist. | This error code is usually generated for a query API, indicating that the contract does not exist. The service performs subsequent processing based on the returned value. |
| 400017 |  | The instance does not exist. | This error code is usually generated for a query API, indicating that the instance does not exist. The service performs subsequent processing based on the returned value. |
| 400023 |  | Calling party dependency error. | This error code is usually generated in the debugging phase. You can delete the microservice information and register the microservice again. |
| 400026 |  | The microservice version does not exist. | This error code is usually generated for a query API, indicating that the version does not exist. The service performs subsequent processing based on the returned value. |
| 400100 |  | The quota is insufficient. | View My Quota and increase quota. |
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
| 401201 |  | Request unauthorized |  |
| 401202 |  | Incorrect account name or password. | Enter the correct account ame and password. |
| 401204 |  | No authorization header |  |
| 403001 |  | Operation permission limited. | Use a proper account to perform operations. |
| SVCSTG.00300401 |  |  |  |
| SVCSTG.00501116 |  |  |  |
| 500003 |  | Internal unknown error. | Try again later or contact technical support. |
| 500011 |  | No endpoint available. | Try again later or contact technical support. |
| SVCSTG.00300605 |  |  |  |
| SVCSTG.00100400 |  |  |  |
| SVCSTG.00100402 |  |  |  |
| SVCSTG.00100414 |  |  |  |
| SVCSTG.00100418 |  |  |  |
| SVCSTG.00100420 |  |  |  |
| SVCSTG.00100422 |  |  |  |
| SVCSTG.00100425 |  |  |  |
| SVCSTG.00100427 |  |  |  |
| SVCSTG.00100449 |  |  |  |
| SVCSTG.00100403 |  |  |  |
| SVCSTG.00100404 |  |  |  |
| SVCSTG.00100408 |  |  |  |
| SVCSTG.00100411 |  |  |  |
| SVCSTG.00100412 |  |  |  |
| SVCSTG.00100424 |  |  |  |
| SVCSTG.00100429 |  |  |  |
| SVCSTG.00100433 |  |  |  |
| SVCSTG.00100436 |  |  |  |
| SVCSTG.00100438 |  |  |  |
| SVCSTG.00100421 |  |  |  |
| SVCSTG.00100428 |  |  |  |
| SVCSTG.00100401 |  |  |  |
| SVCSTG.00100413 |  |  |  |
| SVCSTG.00100419 |  |  |  |
| SVCSTG.00100423 |  |  |  |
| SVCSTG.00100426 |  |  |  |
| SVCSTG.00100432 |  |  |  |
| SVCSTG.00100435 |  |  |  |
| SVCSTG.00100439 |  | elb is already used in other instance of component | Please use other elb instances to deploy |
| SVCSTG.00100441 |  |  |  |
| SVCSTG.00100500 |  |  |  |
| SVCSTG.00100501 |  |  |  |
| SVCSTG.REPO.0400 |  |  |  |
| SVCSTG.REPO.0401 |  |  |  |
| SVCSTG.REPO.0402 |  |  |  |
| SVCSTG.REPO.0403 |  |  |  |
| SVCSTG.REPO.0450 |  |  |  |
| SVCSTG.REPO.0451 |  |  |  |
| SVCSTG.REPO.0452 |  |  |  |
| SVCSTG.REPO.0500 |  |  |  |
| SVCSTG.REPO.0501 |  |  |  |
| CAM.00010003 |  |  | Input name. |
| CAM.00010003 |  |  | Please check req params. |
| CAM.00110002 |  |  | Please check req params. |
| CAM.00070041 |  |  | Please check template id. |
| CAM.00110001 |  |  | Please check instance id. |
| CAM.00110022 |  |  | Check the instance. |
| 404001 |  | The resource does not exist. | Enter valid search criteria. |
| 400002 |  | The service is unhealthy. | Try again later or contact technical support engineers. |
| 400024 |  | Insufficient permissions. | Use a proper account to perform operations. |
| 400025 |  | The port already exists. | Check whether the port is occupied by another instance. |
| 400011 |  | No available backend instance. | Try again later or contact technical support engineers. |
| 400022 |  | The rule does not exist. | This error code is usually generated for a query API, indicating that the rule does not exist. The service performs subsequent processing based on the returned value. |
| SVCSTG.00501103 |  | Empty or invalid billing mode. | Input the billing mode parameter of the engine and check whether the user can create such an engine. |
| 400020 |  | Blacklist and whitelist error. | Modify the parameter value based on the error message. |
| 400021 |  | The rule cannot be modified. | You can modify the microservice information only after changing the version number. |
| 500605 |  | Failed to connect to etcd of the configuration center. | Try again later or contact technical support engineers. |
| 409001 |  | The resource already exists. | Do not create the same record. |
| SVCSTG.00400653 |  | Invalid label or body. | Enter a valid body or label in the query parameter. |
| 400019 |  | The rule already exists. | The rule is repeatedly created. Generally, this error can be ignored. |
| SVCSTG.00400100 |  | Invalid parameter. | Change parameters as prompted. |
| 400018 |  | The tag does not exist. | This error code is usually generated for a query API, indicating that the tag does not exist. The service performs subsequent processing based on the returned value. |
| 500101 |  | No quota. | Try again later or contact technical support engineers. |
| SVCSTG.00400649 |  | Too long key or value. | The configuration item contains 1 to 2048 characters, including digits, letters, and special characters (.-_:[]). The value can contain 1 to 131072 characters, including digits, letters, and special characters ('~!@#$%^&*()_\{}|:"<>?`-[],./=). |
| SVCSTG.00400107 |  | The resource already exists. | Do not create the same record. |
| SVCSTG.00400106 |  | The resource does not exist. | Enter valid search criteria. |
| SVCSTG.00400650 |  | Invalid configuration file. | Upload a valid file. |
| SVCSTG.00400651 |  | The file is empty or in an incorrect format. | The uploaded file is empty or not in JSON format. |
| SVCSTG.00400652 |  | The key or value is empty or is not a string. | The uploaded key or value is null or is not a string. |

