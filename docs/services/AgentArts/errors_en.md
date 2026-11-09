# AgentArts (AgentArts) Error Codes

This file is the model error code table for all operations of the service AgentArts. The "Common Error Codes" section of each operation document references this file.

| Error Code | HTTP Status | Description | Solution |
| --- | --- | --- | --- |
| AgentArts.02000001 | 400 | Incorrect request parameters. | Modify the request parameters based on the reasons stated in the API response. |
| AgentArts.02000100 | 404 | Resource not found. | Check whether the corresponding resource exists based on the specific cause returned by the API. |
| AgentArts.02000101 | 404 | Template not found. | Check whether the corresponding template resource exists based on the specific cause returned by the API. |
| AgentArts.02000200 | 403 | You do not have the permission to perform the operation. | Check whether the permissions are correctly configured. |
| AgentArts.02000201 | 403 | The configuration is not allowed. | Check whether the configuration is correct. |
| AgentArts.02000300 | 401 | Verify authentication info failed. | Use the correct authentication information for access. |
| AgentArts.02000400 | 429 | Too many requests. | Try again later. |
| AgentArts.02000500 | 500 | Connection timed out. | Try again later. |
| AgentArts.02000501 | 500 | Operation failed due to a database error. | Contact technical support to check related backend logs. |
| AgentArts.02000502 | 500 | Failed to refresh the gateway configuration data. | Contact technical support to check related backend logs. |
| AgentArts.02000503 | 500 | Debug failed. | Contact technical support to check related backend logs. |
| AgentArts.02000504 | 500 | Synchronize tool list failed. | Contact technical support to check related backend logs. |
| AgentArts.02000600 | 409 | Failed to create the gateway because the gateway resource is in conflict. | Wait until the gateway change is complete or delete the failed gateways. |
| AgentArts.02000601 | 409 | The gateway name already exists. | Change the gateway name. |
| AgentArts.02000602 | 409 | This operation cannot be performed because the gateway is being changed. | Wait until the gateway change is complete. |
| AgentArts.02000603 | 409 | Too many concurrent operations. | Try again later. |
| AgentArts.02000604 | 409 | Failed to delete the gateway because it is still associated with target resources. | Delete all target resources under the gateway. |
| AgentArts.02010300 | 401 | Verify authentication info failed. |  |
| AgentArts.02010400 | 429 | Too many requests. |  |
| AgentArts.02010500 | 500 | System error. |  |
| AgentArts.02010501 | 500 | Failed to upgrade the WebSocket connection. |  |
| AgentArts.02010502 | 500 | Failed to operate Redis. |  |
| AgentArts.04000001 | 400 | Incorrect request parameters. |  |
| AgentArts.04000002 | 401 | Authentication failed. |  |
| AgentArts.04000003 | 403 | Insufficient permissions. |  |
| AgentArts.04000004 | 404 | Resource not found. |  |
| AgentArts.04000005 | 409 | Operation conflict. |  |
| AgentArts.04000006 | 429 | Too many requests. |  |
| AgentArts.04000000 | 500 | Internal system error. |  |
| AgentArts.01010400 | 400 | Invalid request parameters. |  |
| AgentArts.01010401 | 401 | Authentication failed. |  |
| AgentArts.01010403 | 403 | Insufficient permissions. |  |
| AgentArts.01010405 | 405 | Method not allowed. |  |
| AgentArts.01010429 | 429 | Too many requests. |  |
| AgentArts.01010500 | 500 | Internal server error. |  |
| AgentArts.01010001 | 403 | Account unavailable. |  |
| AgentArts.01010601 | 404 | Space not found. |  |
| AgentArts.01010602 | 409 | Space current state does not allow this operation. |  |
| AgentArts.01010603 | 409 | Resource quota exceeded. |  |
| AgentArts.01010701 | 404 | Strategy not found. |  |
| AgentArts.01010702 | 403 | Builtin strategy cannot be modified. |  |
| AgentArts.01010703 | 403 | Builtin strategy cannot be deleted. |  |
| AgentArts.01010801 | 409 | API Key already bound. |  |
| AgentArts.01010901 | 404 | Job not found. |  |
| AgentArts.01011001 | 400 | Tag limit exceeded. |  |
| AgentArts.01011002 | 403 | System tag is protected. |  |
| AgentArts.01011003 | 400 | Invalid tag parameters. |  |
| AgentArts.01011101 | 503 | No Cell node available. |  |
| AgentArts.01011102 | 503 | No DB Cell node available. |  |
| AgentArts.01011103 | 409 | Metadata check task conflict. |  |
| AgentArts.01011201 | 403 | VPC Endpoint service access denied. |  |
| AgentArts.01011202 | 404 | VPC Endpoint service endpoint not found. |  |
| AgentArts.01011203 | 500 | VPC Endpoint service error. |  |
| AgentArts.01011210 | 403 | DNS service access denied. |  |
| AgentArts.01011211 | 500 | DNS service error. |  |
| AgentArts.01011220 | 500 | KMS service unavailable. |  |
| AgentArts.01011221 | 403 | KMS key access denied. |  |
| AgentArts.01011222 | 400 | KMS key invalid. |  |
| AgentArts.01011223 | 400 | Encryption not supported. |  |
| AgentArts.01011224 | 500 | KMS DEK decryption failed. |  |
| AgentArts.01011225 | 500 | Encryption failed. |  |
| AgentArts.01011226 | 500 | Decryption failed. |  |
| AgentArts.01011230 | 500 | Monitoring service error. |  |
| AgentArts.01011240 | 500 | Endpoint Service error. |  |
| AgentArts.00000140 | 403 | The current user status is disallowed, access is not allowed. | You can contact the administrator to assign a permit, remove the restriction, or purchase additional members to change the status. |
| AgentArts.00000144 | 403 | The current user status is unassigned, access is not allowed. | You can contact the administrator to assign a permit, remove the restriction, or purchase additional members to change the status. |
| AgentArts.10000001 | 400 | Invalid request parameters. | Check the request parameters to ensure they are valid. |
| AgentArts.10000002 | 404 | Resource not found. | Verify that the resource exists and the resource ID is correct. |
| AgentArts.10000003 | 409 | Resource already exists. | Use a different name or delete the existing resource first. |
| AgentArts.10000004 | 403 | Permission denied. Not authorized to perform the operation. | Verify that the current user has the required permissions. |
| AgentArts.10000005 | 403 | Resource quota exceeded. | Release unused resources or apply for a higher quota. |
| AgentArts.10000006 | 429 | Too many requests. | Reduce the request rate and retry later. |
| AgentArts.10000007 | 429 | The number of upload URLs exceeds the limit. | Reduce the number of files uploaded at a time and retry. |
| AgentArts.10000008 | 500 | Internal server error. | Contact technical support or retry later. |
| AgentArts.10004032 | 403 | Permit validation disallowed the operation. | Verify that the current user is allowed to perform the operation. |
| AgentArts.10004031 | 403 | Permit validation found no permission assigned to the current user. | Verify that the current user has been assigned the required permissions. |
| AgentArts.10004033 | 403 | The number of evaluation tasks for the current user exceeds the quota. Please try again later. | The number of evaluation tasks for the current user exceeds the quota. Please try again later. |
| AgentArts.10004034 | 403 | The current number of online evaluation tasks running for the user exceeds the quota. Please try again later. | The current number of online evaluation tasks running for the user exceeds the quota. Please try again later. |
| AgentArts.10004035 | 403 | The number of synthesis tasks for the current user exceeds the quota. Please try again later. | The number of synthesis tasks for the current user exceeds the quota. Please try again later. |
| AgentArts.10004036 | 403 | The current number of synthesis tasks running for the user exceeds the quota. Please try again later.  | The current number of synthesis tasks running for the user exceeds the quota. Please try again later.  |
| AgentArts.10004037 | 403 | The number of evaluators for the current user exceeds the quota. Please try again later.  | The number of evaluators for the current user exceeds the quota. Please try again later.  |
| AgentArts.10004038 | 403 | The number of datasets for the current user exceeds the quota. Please try again later.  | The number of datasets for the current user exceeds the quota. Please try again later.  |
| AgentArts.10004039 | 403 | The number of labels for the current user exceeds the quota. Please try again later.  | The number of labels for the current user exceeds the quota. Please try again later.  |
| AgentArts.05000001 | 500 | Internal Server Error. | System error. Please try again later. |
| AgentArts.05000002 | 500 | JSON handle error. | Please check if the request parameters comply with the interface specification. |
| AgentArts.05001001 | 400 | StartTime can not bigger than EndTime or Time interval is too large. | Please verify that the start time of the input parameters is earlier than the end time. |
| AgentArts.05001003 | 400 | Invalid parameter. | Please check if the request parameters comply with the interface specification. |
| AgentArts.05001005 | 404 | Resource does not exist. | Please check if the request parameters comply with the interface specification. |
| AgentArts.05001006 | 404 | Resource already exists. | Please check if the request parameters comply with the interface specification. |
| AgentArts.05001007 | 403 | No permission. | Please confirm that the current user has permission to call this interface. |
| AgentArts.05001008 | 400 | Invalid param. | Please check if the request parameters comply with the interface specification. |
| AgentArts.05001009 | 403 | Dependency service has no permission to access. | Please check the permissions of the current account for services such as AOM, APM, and LTS. |
| AgentArts.05001010 | 500 | Datasource init failed. | Initialization failed. Please try again later. |
| AgentArts.05004003 | 403 | Authorization failed, access denied. | Please confirm that the current user has permission to call this interface. |
| AgentArts.05005000 | 500 | Internal Server Error. | System error. Please try again later. |
| AgentArts.05008004 | 429 | Too many requests. | Please try again later |
| AgentArts.05030001 | 400 | Not support sentence. | Please check if the request parameters comply with the interface specification. |
| AgentArts.05040001 | 400 | Account unverified. | Check whether the current account has completed real-name authentication. |
| AgentArts.05040002 | 400 | Account suspended. | Check whether the current account is frozen. |
| AgentArts.05040003 | 400 | Account restricted. | Check whether the current account is restricted. |
| AgentArts.05040005 | 400 | Member not assigned. | The current account is not authorized. Please use an administrator account to grant authorization. |
| AgentArts.05040006 | 400 | Member disallowed. | The current account is restricted from access. Please use an administrator account to lift the restriction. |
| AgentArts.05040007 | 400 | CBC freeze. | Check whether the current account is frozen. |
| AgentArts.05080005 | 500 | Subscribe ops error. | Activation failed. Please try again later. |
| AgentArts.05080006 | 200 | No subscription. | Please subscribe to the service and try again. |
| AgentArts.05080007 | 400 | Account has been frozen. | Check whether the current account is frozen. |
| AgentArts.05090001 | 400 | Non-beta user. | The user has applied for public beta access. |
| AgentArts.05001013 | 409 | When accessing agent observability, the quota limit has been reached. Current quota: {current_quota}.  | Please delete the relevant resources or contact the technical customer consultant to expand the quota. |
| AgentArts.05001015 | 429 | Tenant resource quota exhausted, please retry later. | Try again later or reduce the request frequency. |
| AgentArts.07000001 | 500 | Internal system error | Please retry later. If the problem persists, submit a ticket. |
| AgentArts.07000002 | 400 | Request JSON format is invalid and cannot be parsed | Please check the request body JSON format and retry. |
| AgentArts.07000003 | 400 | Invalid request parameter | Please check the request parameter name and value. |
| AgentArts.07000004 | 403 | Unauthorized access | Please verify your account has the required permissions, or contact the administrator. |
| AgentArts.07000005 | 403 | Enterprise or professional edition not purchased | Please purchase the enterprise or professional edition in the console. |
| AgentArts.07000006 | 403 | Service status is abnormal | Please check the service status. If expired or frozen, renew or unfreeze it. |
| AgentArts.07000007 | 403 | Account is suspended; create, update, and delete are not allowed | Please contact the administrator to restore the account. |
| AgentArts.07000008 | 403 | Account is suspended; create and update are not allowed | Please contact the administrator to restore the account. |
| AgentArts.07000009 | 400 | Invalid parameter | Please check the parameter value meets the API documentation requirements. |
| AgentArts.07000010 | 403 | No CU on-demand order found | Please purchase a CU on-demand plan in the console. |
| AgentArts.07000011 | 403 | Member has not been assigned a license | The administrator should assign a license to the member. |
| AgentArts.07000012 | 403 | Member access is restricted | The administrator should remove the access restriction for the member. |
| AgentArts.07000013 | 400 | Tags cannot be empty | Please add at least one tag. |
| AgentArts.07000014 | 400 | Tag count exceeds the limit (max 20) | Please remove excess tags, keeping no more than 20. |
| AgentArts.07000015 | 400 | Tag key cannot be empty | Please provide a tag key. |
| AgentArts.07000016 | 400 | Tag key exceeds the maximum length (128 characters) | Please shorten the tag key. |
| AgentArts.07000017 | 400 | Tag key contains invalid characters | Please use only valid characters such as letters, digits, Chinese, underscores, and hyphens. |
| AgentArts.07000018 | 400 | Tag value exceeds the maximum length (255 characters) | Please shorten the tag value. |
| AgentArts.07000019 | 400 | Tag value contains invalid characters | Please use only valid characters such as letters, digits, Chinese, underscores, and hyphens. |
| AgentArts.07000020 | 400 | Duplicate tag key | Please remove the duplicate tag key or use a different key name. |
| AgentArts.07000021 | 400 | Tag key and value counts do not match | Please ensure each tag key has a corresponding tag value. |
| AgentArts.07000022 | 400 | Invalid tag match policy | Please select a valid tag match policy. |
| AgentArts.07000023 | 400 | Invalid pagination parameter | Please check the pagination parameters (page number, page size). |
| AgentArts.07010001 | 404 | Tuning task does not exist | Please verify the task ID or check the task list. |
| AgentArts.07010002 | 400 | Current task status does not allow this operation | Please wait until the task is in an operable state. |
| AgentArts.07010003 | 500 | Tuning task submission failed | Please retry later. If the problem persists, submit a ticket. |
| AgentArts.07010004 | 400 | Current deployment task status does not allow this operation | Please wait until the deployment task is in an operable state. |
| AgentArts.07010005 | 404 | Model product does not exist | Please verify the model product ID. |
| AgentArts.07010006 | 404 | Deployment task does not exist | Please verify the deployment task ID or check the deployment list. |
| AgentArts.07010007 | 409 | Tuning task name already exists | Please use a different task name. |
| AgentArts.07010008 | 400 | The selected agent does not support tuning | Please select an agent type that supports tuning. |
| AgentArts.07010009 | 400 | Dataset item count exceeds the limit | Please reduce the dataset item count. |
| AgentArts.07010010 | 400 | Invalid log configuration | Please check the log configuration parameters. |
| AgentArts.07010011 | 400 | Invalid reward setting | Please check the reward setting parameters. |
| AgentArts.07010012 | 429 | Concurrent task limit reached | Please wait for some tasks to complete or reduce the number of concurrent tasks. |
| AgentArts.07010013 | 404 | Tuning task does not exist in RMS | Please verify the task ID or check if the task has been deleted. |
| AgentArts.07010014 | 429 | Insufficient computing resources | Please retry later or choose a time with sufficient resources. |
| AgentArts.07010015 | 404 | Tuning task example configuration does not exist | Please verify the example configuration ID. |
| AgentArts.07010016 | 409 | Task log is being synced, operation temporarily unavailable | Please wait for the log sync to complete. |
| AgentArts.07010017 | 404 | Log group does not exist | Please verify the log group name. |
| AgentArts.07010018 | 404 | Log stream does not exist | Please verify the log stream name. |
| AgentArts.07010019 | 429 | Model tuning task count limit reached | Please delete unused tuning tasks or contact the administrator to adjust the quota. |
| AgentArts.07010020 | 429 | Concurrent model tuning task limit reached | Please wait for some tasks to complete before submitting new ones. |
| AgentArts.07010021 | 429 | Agent tuning task count limit reached | Please delete unused tuning tasks or contact the administrator to adjust the quota. |
| AgentArts.07010022 | 429 | Concurrent agent tuning task limit reached | Please wait for some tasks to complete before submitting new ones. |
| AgentArts.07010023 | 429 | Analysis task count limit reached | Please delete unused analysis tasks or contact the administrator to adjust the quota. |
| AgentArts.07010024 | 429 | Concurrent analysis task limit reached | Please wait for some tasks to complete before submitting new ones. |
| AgentArts.07010025 | 400 | Invalid regex format in reward rule | Please check the regex syntax in the reward rule. |
| AgentArts.07010026 | 400 | Invalid code interpreter ID | Please verify the code interpreter ID exists and is correctly formatted. |
| AgentArts.07010027 | 400 | Invalid agent parameter | Please check the agent parameter configuration. |
| AgentArts.07010028 | 500 | Failed to read example file | Please retry later. If the problem persists, submit a ticket. |
| AgentArts.07010029 | 404 | Resource usage record not found | Please verify the resource usage record ID. |
| AgentArts.07010030 | 400 | Invalid quota type | Please use a supported quota type. |
| AgentArts.07010031 | 429 | Quota exhausted | Please delete unused tasks to release quota or contact the administrator to adjust it. |
| AgentArts.07010032 | 500 | Quota configuration parse failed | Please retry later. If the problem persists, submit a ticket. |
| AgentArts.07010033 | 400 | Quota value out of range | Please set the quota value between the allowed minimum and maximum. |
| AgentArts.07990001 | 404 | Resource does not exist | Please verify the resource ID or check if the resource has been deleted. |
| AgentArts.07990002 | 500 | System thread pool error | Please retry later. If the problem persists, submit a ticket. |
| AgentArts.07010034 | 503 | Model optimization service is not available. ModelArts has not been purchased in the current environment. | Please contact administrator to purchase ModelArts service and retry. |
| AgentArts.07010035 | 429 | Model deployment task count limit reached | Please delete unused deployment tasks or contact the administrator to adjust the quota. |
| AgentArts.07010036 | 400 | Reward rule list is empty | Please add at least one reward rule. |
| AgentArts.07010037 | 400 | GENERATIVE reward setting parameters are missing | Please check that the GENERATIVE reward's rubric, modelName, and apikey parameters are complete. |
| AgentArts.07010038 | 400 | CODE reward setting parameters are missing | Please check that the CODE reward's code and codeInterpreterId parameters are complete. |
| AgentArts.07020001 | 400 | Analysis task count exceeds limit | Please delete unused analysis tasks or contact the administrator to adjust the quota. |
| AgentArts.07020002 | 400 | Active analysis task count exceeds limit | Please wait for some tasks to complete or reduce the number of concurrent tasks. |
| AgentArts.07020003 | 404 | Analysis task does not exist | Please verify the task ID or check if the task has been deleted. |
| AgentArts.07020004 | 400 | Analysis task name already exists | Please modify the task name and retry. |
| AgentArts.07020005 | 400 | Current analysis task status does not allow this operation | Please check the task status, or stop/complete the task before retrying. |
| AgentArts.07020006 | 400 | Once-off analysis task cannot be paused | Once-off tasks cannot be paused, please wait for completion. |
| AgentArts.07020007 | 400 | Analysis task is currently running, stop it before deletion | Please stop the analysis task before deleting it. |
| AgentArts.02000002 | 400 | The inbound identity configuration is incorrect: the discovery address is unreachable. | Provide the correct Discovery address. |
| AgentArts.02000003 | 400 | Invalid debug method. | Use a valid debug method (initialize, tools/list or tools/call). |
| AgentArts.02000202 | 403 | Insufficient gateway quota. | Contact technical support to increase the quota. |
| AgentArts.02000203 | 403 | Insufficient quota for target resources that can be created on the gateway. | Contact technical support to increase the quota. |
| AgentArts.02000204 | 403 | Operation not supported. The tenant has not enabled the service. | Enable the service first. |
| AgentArts.02000205 | 403 | This operation cannot be performed because the tenant is restricted or frozen. | Renew the subscription or contact technical support. |
| AgentArts.02000206 | 403 | Insufficient quota for model providers. | Contact technical support to increase the quota. |
| AgentArts.02000207 | 403 | Insufficient quota for models under the model provider. | Contact technical support to increase the quota. |
| AgentArts.02000208 | 403 | Insufficient quota for model proxies under the model provider. | Contact technical support to increase the quota. |
| AgentArts.02000209 | 403 | Insufficient quota for total model proxies. | Contact technical support to increase the quota. |
| AgentArts.02000505 | 500 | Failed to sync gateway configuration. | Contact technical support to check related backend logs. |
| AgentArts.02000605 | 409 | Gateway status conflict. | Ensure the gateway is in ACTIVE status before debugging. |
| AgentArts.02000606 | 409 | Failed to upgrade the gateway because gateway is already at default version. | Do not upgrade the gateway. |
| AgentArts.02000607 | 409 | Failed to rollback the gateway because gateway does not have last version to rollback. | Do not rollback the gateway. |
| AgentArts.02000608 | 409 | Failed to delete the template because it is still associated with gateway resources. | Delete all gateway resources of the template. |
| AgentArts.02000609 | 409 | Failed to delete the model provider because it still has associated resources. | Remove all associated model proxies and model services first. |
| AgentArts.02000610 | 409 | Network mode change is not supported when the model provider is associated with model proxies. | Disassociate all model proxies before changing network configuration. |
| AgentArts.02000611 | 409 | Cannot delete the last model service when model proxies are associated. | Disassociate model proxies or add more model services before deleting. |
| AgentArts.02000612 | 409 | The model provider name already exists. | Change the model provider name. |
| AgentArts.02000613 | 409 | The model service name already exists. | Change the model service name. |
| AgentArts.02000614 | 409 | The model proxy name already exists. | Change the model proxy name. |

