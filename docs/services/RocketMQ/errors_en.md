# RocketMQ (RocketMQ) Error Codes

This file is the model error code table for all operations of the service RocketMQ. The "Common Error Codes" section of each operation document references this file.

| Error Code | HTTP Status | Description | Solution |
| --- | --- | --- | --- |
| DMS.00400078 | 100 | The maximum bandwidth ratio between production and consumption cannot exceed limit value. | Adjust the ratio of production to consumption bandwidth. |
| DMS.00400002 | 400 | Invalid project ID. | Check the project ID format. |
| DMS.00400004 | 400 | The request body is empty. | Check the request body. |
| DMS.00400005 | 400 | Check the project ID format. | Check the message body format. |
| DMS.00400007 | 400 | Unsupported type. | Check the type. |
| DMS.00400008 | 400 | Unsupported version. | Check the version. |
| DMS.00400009 | 400 | Invalid product_id in the request. | Check the product_id parameter. |
| DMS.00400010 | 400 | Invalid instance name. The name must be 4 to 64 characters long. Only letters, digits, underscores (_), and hyphens (-) are allowed. | Check the instance name. |
| DMS.00400011 | 400 | The instance description can contain a maximum of 1024 characters. | Check the instance description. |
| DMS.00400012 | 400 | The password does not meet the complexity requirements. | Check whether the password meets the requirements.
A password:
  - Can contain 8 to 32 characters. 
  - Must contain at least three of the following character types: letters, digits, and special characters `~!@#$%^&*()-_=+\|[{}]:'", ./?
   - Cannot be a weak password. |
| DMS.00400013 | 400 | Request parameter vpc_id is empty. | Check the vpc_id parameter. |
| DMS.00400014 | 400 | Request parameter security_group_id is empty. | Check the security_group_id parameter. |
| DMS.00400015 | 400 | Invalid username. A username must be 4 to 64 characters long and consist of only letters, digits, and hyphens (-). | Check the username. |
| DMS.00400016 | 400 | Request parameter subnet_id is empty. | Check the subnet_id parameter. |
| DMS.00400017 | 400 | A background task associated with this instance is running. | Try again later. |
| DMS.00400018 | 400 | The subnet must exist in the VPC. | Check the subnet. |
| DMS.00400019 | 400 | The password does not meet the complexity requirements. | Check whether the password meets the requirements. |
| DMS.00400020 | 400 | DHCP must be enabled for the subnet. | Check the DHCP status. |
| DMS.00400021 | 400 | Invalid isAutoRenew in the request. | Check the isAutoRenew parameter. |
| DMS.00400022 | 400 | The engine and product ID parameters do not match. | Check the engine parameter. |
| DMS.00400026 | 400 | This operation is not allowed when the instance is in the current state. | Check the instance status. |
| DMS.00400028 | 400 | The specCode does not exist during the advanced feature query. | Check the origin_spec_code parameter. |
| DMS.00400029 | 400 | The specCode does not exist during the advanced feature query. | Check the origin_spec_code parameter. |
| DMS.00400030 | 400 | Invalid instance ID. | Check the id parameter. |
| DMS.00400035 | 400 | Insufficient instance quota. | Apply for a higher quota. |
| DMS.00400037 | 400 | Request parameter instanceParams is not in JSON format or contains invalid characters. | Check the request parameter. |
| DMS.00400038 | 400 | The periodNum parameter in the request must be an integer. | Check the periodNum parameter. |
| DMS.00400039 | 400 | The quota limit has been reached. | Apply for a higher quota. |
| DMS.00400042 | 400 | The AZ does not exist. | Check the AZ. |
| DMS.00400045 | 400 | The instance cannot be unfrozen because it is not frozen. | Check the instance status. |
| DMS.00400046 | 400 | The security group does not exist. | Check the security group. |
| DMS.00400047 | 400 | Invalid periodType in the request. | Check the periodType parameter. |
| DMS.00400048 | 400 | The security group must have both outbound and inbound rules with protocols set to ANY. | Check the security group rules. |
| DMS.00400049 | 400 | The AZ does not support IPv6. | Select another AZ. |
| DMS.00400051 | 400 | The package for upgrading the instance to the target version is not found. | Select another target version. |
| DMS.00400052 | 400 | Only running instances can be upgraded. | Try again later. |
| DMS.00400053 | 400 | The target version is the same as the current version. | Select another target version. |
| DMS.00400055 | 400 | Resources, such as ECS and volume resources, are insufficient. | Try again later. |
| DMS.00400060 | 400 | The instance name already exists. | Check the instance name. |
| DMS.00400061 | 400 | Invalid instance ID. | Check the instance ID. |
| DMS.00400062 | 400 | Invalid request parameters. | Check the request parameters. |
| DMS.00400063 | 400 | Invalid configuration parameter {0}. | Check the parameter. |
| DMS.00400064 | 400 | The action parameter in the request must be delete or restart. | Check the action parameter. |
| DMS.00400065 | 400 | The instances parameter in the request is empty. | Check the instances parameter. |
| DMS.00400066 | 400 | Invalid configuration parameter {0}. | Check the parameter. |
| DMS.00400067 | 400 | Request parameter available_zones must be an array that contains only one AZ ID. | Check the available_zones parameter. |
| DMS.00400068 | 400 | The VPC does not exist. | Check the VPC. |
| DMS.00400070 | 400 | Invalid task ID. | Check the task ID. |
| DMS.00400077 | 400 | Too few IP addresses in the selected subnet. | Select another subnet with sufficient IP addresses. |
| DMS.00400081 | 400 | The instance name already exists. | Check the instance name. |
| DMS.00400082 | 400 | The instance ID already exists. | Check the instance ID. |
| DMS.00400085 | 400 | The message body is not in JSON format or contains invalid characters. | Check the message body. |
| DMS.00400099 | 400 | Instances ({}) in the Creating, Starting, Stopping, or Restarting state cannot be deleted. | Check the instance status. |
| DMS.00400100 | 400 | The instances array can contain a maximum of 50 instance IDs. | Check the instance quantity. |
| DMS.00400101 | 400 | The name of a topic in a Kafka instance must be 4 to 64 characters long and start with a letter. Only letters, digits, underscores (_), and hyphens (-) are allowed. | Check the topic name. |
| DMS.00400102 | 400 | The number of partitions created for a topic in a Kafka instance must be within the range of 1-200. | Check the number of partitions of the topic. |
| DMS.00400103 | 400 | The number of replicas created for a topic in a Kafka instance must be within the range of 1-20. | Check the number of replicas of the topic. |
| DMS.00400105 | 400 | The aging time of a topic in a Kafka instance must be within the range of 1-168. | Check the aging time of the topic. |
| DMS.00400106 | 400 | Invalid maintenance time window. | Check the maintenance time window parameter. |
| DMS.00400107 | 400 | A specification modification order for the instance is pending. | Process the order first. |
| DMS.00400108 | 400 | A specification modification order for the instance is being processed. | Try again later. |
| DMS.00400124 | 400 | The maximum number of disk expansion times has been reached. | Check the maximum number of disk expansion times. |
| DMS.00400125 | 400 | Invalid SPEC_CODE. | Check SPEC_CODE. |
| DMS.00400126 | 400 | Invalid time period for yearly/monthly billing. | Check the time period for yearly/monthly billing. |
| DMS.00400127 | 400 | The instance does not support retention policy changes. | Contact technical support. |
| DMS.00400128 | 400 | Invalid public access parameters. | Check the public access parameters. |
| DMS.00400129 | 400 | The instance version does not support this operation. | Contact technical support. |
| DMS.00400133 | 400 | Invalid connector task quota. | Contact technical support. |
| DMS.00400134 | 400 | An unpaid order exists. | Pay for the order first. |
| DMS.00400135 | 400 | Disk encryption is not supported. | Do not enable disk encryption. |
| DMS.00400136 | 400 | The disk encryption key is empty. | Check the disk encryption key. |
| DMS.00400137 | 400 | The disk encryption key is not enabled. | Enable the disk encryption key. |
| DMS.00400142 | 400 | Timestamp is invalid. | Enter a correct timestamp. |
| DMS.00400500 | 400 | Invalid disk space. | Check the disk space. |
| DMS.00400800 | 400 | Invalid request parameter. | Check the request parameters. |
| DMS.00400802 | 400 | Configure access mode failed. Plaintext or ciphertext access already enabled. | Please check whether the protocol has been enabled. |
| DMS.00400861 | 400 | The number of replicas in the topic to be created is greater than the number of available brokers. | Contact technical support. |
| DMS.00400867 | 400 | Failed to create the Smart Connect task. | Contact technical support. |
| DMS.00400868 | 400 | Failed to stop the Smart Connect task. | Try again later. |
| DMS.00400869 | 400 | Failed to start the Smart Connect task. | Try again later. |
| DMS.00400870 | 400 | Failed to verify the Smart Connect task. | Try again later. |
| DMS.00400872 | 400 | Failed to restart the Smart Connect task. | Try again later. |
| DMS.00400873 | 400 | Failed to modify the Smart Connect task. | Contact technical support. |
| DMS.00400874 | 400 | The topic has been used in another Smart Connect task. | Check the topic and try again. |
| DMS.00400876 | 400 | The topic does not exist. | Check the topic and try again. |
| DMS.00400882 | 400 | The topic offset cannot be deleted: The topic is subscribed by the current consumer group. | Cancel the subscription relationship between the topic and the consumer group. |
| DMS.00400970 | 400 | Invalid plugin name | Check the plugin list. |
| DMS.00400971 | 400 | The instance ssl is off. | View the instance details and check whether SSL is enabled. |
| DMS.00400973 | 400 | The topic consumer group is queried too frequently. | Ensure that there is only one request per instance at any time. |
| DMS.00400975 | 400 | Failed to query topics. | Check whether the topic exists. |
| DMS.00404033 | 400 | The RabbitMQ disk space cannot be expanded. | Scale out the RabbitMQ cluster. |
| DMS.00500033 | 400 | Failed to access EPS to update the project | Contact technical support. |
| DMS.00500960 | 400 | Invalid user AK/SK. | Correct the user AK/SK and try again. |
| DMS.00500978 | 400 | Consumer group name exists. | Please check the consumer group name. |
| DMS.00500980 | 400 | Partition reassigning. | Please check partition reassignment. |
| DMS.00500982 | 400 | Insufficient broker disk. | Check target broker disk capacity. |
| DMS.00500986 | 400 | Your account is suspended. | Contact the billing center. |
| DMS.00500987 | 400 | Insufficient balance. | Top up your account and try again later. |
| DMS.10240002 | 400 | The maximum number of queried queues has been reached. | Check the queue quantity. |
| DMS.10240004 | 400 | Invalid tag name. | Check the tag name. |
| DMS.10240005 | 400 | Invalid project ID. | Check the project ID format. |
| DMS.10240007 | 400 | The name contains invalid characters. | Check the name. |
| DMS.10240009 | 400 | The message body is not in JSON format or contains invalid characters. | Check the message body. |
| DMS.10240010 | 400 | The description contains invalid characters. | Check the description. |
| DMS.10240011 | 400 | The name can contain 1 to 64 characters. | Check the name length. |
| DMS.10240012 | 400 | The name can contain 1 to 32 characters. | Check the name length. |
| DMS.10240013 | 400 | The description can contain a maximum of 160 characters. | Check the description length. |
| DMS.10240014 | 400 | The number of consumable messages is not within the allowed range. | Check the number of consumable messages. |
| DMS.10240015 | 400 | Invalid queue ID. | Check the queue ID. |
| DMS.10240016 | 400 | Invalid group ID. | Check the group ID. |
| DMS.10240017 | 400 | The queue already exists. | Check whether the queue exists. |
| DMS.10240018 | 400 | The consumer group already exists. | Check whether the consumer group exists. |
| DMS.10240019 | 400 | The number of consumer groups exceeds the upper limit. | Check the number of consumer groups. |
| DMS.10240020 | 400 | Insufficient quota. | Check the quota. |
| DMS.10240021 | 400 | The value of time_wait is not within the range of 1-60. | Check the value of time_wait. |
| DMS.10240022 | 400 | The value of max Consume Count must be within the range of 1-100. | Check the value of max Consume Count. |
| DMS.10240027 | 400 | The value of retention_hours must be an integer in the range of 1-72. | Check the value of retention_hours. |
| DMS.10240028 | 400 | Non-kafka queues do not support retention_hours. | Check whether the queue is a Kafka queue. If not, do not set retention_hours. |
| DMS.10240032 | 400 | The queue is being created. | Check whether the queue is being created. |
| DMS.10240035 | 400 | The tag key of the queue is empty or too long. | Check the tag key of the queue. |
| DMS.10240036 | 400 | The tag key of the queue contains invalid characters. | Check the tag key of the queue. |
| DMS.10240038 | 400 | The tag value is too long. | Check the tag value of the queue. |
| DMS.10240039 | 400 | The tag value contains invalid characters. | Check the tag value of the queue. |
| DMS.10240040 | 400 | You can only create or delete tags. | Check whether the operation meets the requirements. |
| DMS.10240041 | 400 | You can only filter or count tags. | Check whether the operation meets the requirements. |
| DMS.10240042 | 400 | The number of records on each page for pagination query exceeds the upper limit. | Check the page size. |
| DMS.10240043 | 400 | The offset for pagination query exceeds the upper limit. | Check the paging offset. |
| DMS.10240044 | 400 | A maximum of 10 tags can be created. | Check the tag quantity. |
| DMS.10240045 | 400 | The tag key has been used. | Check whether the tag key has been used. |
| DMS.10540001 | 400 | The message body contains invalid fields. | Check the message body. |
| DMS.10540003 | 400 | Message ack status must be either success or fail. It should not be {status}. | Check whether the status meets the requirements. |
| DMS.10540004 | 400 | Request error. The queue or group name does not match the handler. | Check whether the queue or group name matches the handler. |
| DMS.10540010 | 400 | The request format is incorrect. {Error description} | Check the request format. |
| DMS.10540011 | 400 | The message size is {message size}, larger than the size limit {max allowed size}. | Check the request body size. |
| DMS.10540012 | 400 | The message body is not in JSON format or contains invalid characters. | Check the message body format. |
| DMS.10540014 | 400 | The URL contains invalid parameters. | Check the URL parameters. |
| DMS.10540202 | 400 | The request format is incorrect. {Error description} | Check the request format. |
| DMS.10542204 | 400 | Failed to consume messages. {Error description} | Check the error information and rectify the fault accordingly. |
| DMS.10542205 | 400 | Failed to obtain the consumption instance because the handler does not exist. This may be because the consumer instance is released 1 minute after the message is consumed. | Check the handler. |
| DMS.10542206 | 400 | The value of ack_wait must be within the range of 15-300. | Check the value of ack_wait. |
| DMS.10542209 | 400 | The handler does not exist because the handler fails to be parsed, the message consumption times out, or the message consumption is repeatedly acknowledged. | Check whether the handler or consumption acknowledgment times out. |
| DMS.10542214 | 400 | The request format is incorrect. {Error description} | Check the request format. |
| DMS.111400024 | 400 | Feature not available to the tenant. | Please contact technical support. |
| DMS.111400860 | 400 | Instance partition is not enough. Total partition is over the partition limitation. | Check whether the partition quantity is exceeded. |
| DMS.40001016 | 400 | Invalid Kafka config for connector. | Check the configuration based on the error message and fix it. |
| DMS.40050005 | 400 | Requested topic already exists. | Please check the requested topic. |
| DMS.40050015 | 400 | Consumer group exists. | Please check the consumer group. |
| DMS.50050004 | 400 | The consumer group is offline. | Start the consumer instance in the consumer group. |
| DMS.10240101 | 401 | Invalid token. | Check whether the token is valid. |
| DMS.10240102 | 401 | The token has expired. | Check whether the token has expired. |
| DMS.10240103 | 401 | The token is missing. | Check whether the token is missing. |
| DMS.10240104 | 401 | The project ID and token do not match. | Check whether the project ID matches the token. |
| DMS.00403002 | 403 | You cannot perform operations on DMS because you only have read permissions. | Check the tenant permission. |
| DMS.00403003 | 403 | This role does not have the permissions to perform this operation. | Check the role permission. |
| DMS.00403007 | 403 | Action does not allow to be performed. | Please check your permissions. |
| DMS.10240304 | 403 | The quota of a queue or consumer group cannot be smaller than the used amount. | Check the quota. |
| DMS.10240306 | 403 | The tenant has been frozen. You cannot perform operations on DMS. | Check the tenant status. |
| DMS.10240307 | 403 | The consumer group quota must be within the range of 1-10. | Check whether the number of consumer groups exceeds the quota. |
| DMS.10240308 | 403 | The queue quota must be within the range of 1-20. | Check whether the number of queues exceeds the quota. |
| DMS.10240309 | 403 | Access denied. You cannot perform operations on DMS. | Check whether you have the permission required to perform this operation. |
| DMS.10240310 | 403 | The tenant has read-only permissions and cannot perform operations on DMS. | Check the tenant permission. |
| DMS.10240311 | 403 | This role does not have the permissions required to perform operations on DMS. | Check the role permission. |
| DMS.10240312 | 403 | The tenant is restricted and cannot perform operations on DMS. | Check the role permission. |
| DMS.00404001 | 404 | The requested URL does not exist. | Check the URL. |
| DMS.00404022 | 404 | The instance does not exist. | Check whether the instance exists. |
| DMS.00404024 | 404 | Connector does not exist. | Check the connector. |
| DMS.00404026 | 404 | The dumping task does not exist. | Check the dumping task. |
| DMS.00404027 | 404 | Connector already exists. | Check the connector. |
| DMS.00404029 | 404 | The dumping task quota has been reached. | Check the dumping task quota. |
| DMS.10240401 | 404 | The queue ID is incorrect or is not found. | Check whether the queue ID exists and is correct. |
| DMS.10240405 | 404 | The consumption group ID is incorrect or is not found. | Check whether the consumer group ID exists and is correct. |
| DMS.10240406 | 404 | The URL or endpoint does not exist. | Check whether the URL or endpoint exists and is correct. |
| DMS.10240407 | 404 | The request is sent too frequently and flow control is being performed. Please try again later. | Try again later. |
| DMS.10240426 | 404 | No tags containing this key exist. | Check the tag. |
| DMS.10540401 | 404 | The queue name does not exist. | Check whether the queue name exists. |
| DMS.00405001 | 405 | The request method is not allowed. | Check the request method. |
| DMS.111501024 | 408 | Message query timeout | Please query later |
| 111500032 | 500 | Create order failed. | Please contact technical support. |
| DMS.00500000 | 500 | Internal service error. | Contact technical support. |
| DMS.00500006 | 500 | Internal service error. | Contact technical support. |
| DMS.00500017 | 500 | Internal service error. | Contact technical support. |
| DMS.00500024 | 500 | Internal service error. | Contact technical support. |
| DMS.00500025 | 500 | Internal service error. | Contact technical support. |
| DMS.00500041 | 500 | Internal service error. | Contact technical support. |
| DMS.00500052 | 500 | Failed to submit the instance upgrade job. | Contact technical support. |
| DMS.00500053 | 500 | The specified instance node is not found. | Contact technical support. |
| DMS.00500054 | 500 | Failed to generate the password. | Contact technical support. |
| DMS.00500070 | 500 | Failed to configure the instance. | Contact technical support. |
| DMS.00500071 | 500 | Failed to create the instance backup policy. | Contact technical support. |
| DMS.00500094 | 500 | Internal service error. | Contact technical support. |
| DMS.00500106 | 500 | Internal service error. | Contact technical support. |
| DMS.00500990 | 500 | Failed to update topics. | Contact technical support. |
| DMS.00501000 | 500 | Failed to create agency | check whether the current user has the agency permission. |
| DMS.00501001 | 500 | Failed to get agency roleId. | Retry the request later. |
| DMS.00501002 | 500 | Failed to query the role ID based on the role name. | Check whether the role name in the request is correct. |
| DMS.00501003 | 500 | Failed to grant role to agency. | Try again later, or contact technical support |
| DMS.00501010 | 500 | The product specification does not exist. | Contact technical support. |
| DMS.00501011 | 500 | Failed to query the product ID from CBC. | Contact technical support. |
| DMS.00501012 | 500 | Smart Connect tasks exist. | Delete all Smart Connect tasks. |
| DMS.10250002 | 500 | Internal service error. | Contact technical support. |
| DMS.10250003 | 500 | Internal service error. | Contact technical support. |
| DMS.10250004 | 500 | Internal service error. | Contact technical support. |
| DMS.10250005 | 500 | Internal communication error. | Contact technical support. |
| DMS.10250006 | 500 | Internal service error. | Contact technical support. |
| DMS.10550035 | 500 | tag_type must be either 'or' or 'and'. | Check tag_type. |
| DMS.00501118 | 501 | Insufficient CPU quota. | Apply for CPU quota. |
| DMS.111501026 | 501 | Maximum bytes per query reached. | Shorten the time range to ensure that the number of queried bytes does not exceed the limit, or use other methods to query data. |
| DMS.111501025 | 503 | Message query busy | Please query later |

