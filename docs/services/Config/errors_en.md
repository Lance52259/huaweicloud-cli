# Config (Config) Error Codes

This file is the model error code table for all operations of the service Config. The "Common Error Codes" section of each operation document references this file.

| Error Code | HTTP Status | Description | Solution |
| --- | --- | --- | --- |
| RMS.00010001 |  | region invalid | Specify a valid region. |
| RMS.00010002 |  | resource type invalid | Specify a valid value for resource type. |
| RMS.00010003 |  | service invalid | Specify a valid value for service. |
| RMS.00010004 |  | invalid parameter | Specify a valid value for parameter. |
| RMS.00010005 |  | resource not found | Check whether the resource exists. |
| RMS.00010007 |  | The max length of domainId must be less than or equal to 36 | Specify a valid value for domainId. |
| RMS.00010008 |  | domainId is illegal | Specify a valid value for domainId. |
| RMS.00010009 |  | The max length of name must be less than or equal to 64 | Enter 1 to 256 characters for id. |
| RMS.00010010 |  | id is illegal | Specify a valid value for id. |
| RMS.00010011 |  | The max length of name must be less than or equal to 64 | Check the request parameter |
| RMS.00010012 |  | name is illegal | Specify a valid value for name. |
| RMS.00010013 |  | The size of resource type array must be between 1 and 100 | Enter 1 to 100 resource types. |
| RMS.00010014 |  | The max length of resource type must must be less than or equal to 40 | Enter 1 to 40 characters for resource type. |
| RMS.00010015 |  | resource type is illegal | Specify a valid value for resource type. |
| RMS.00010016 |  | The size of region id array must be between 1 and 10 | Enter 1 to 10 region IDs. |
| RMS.00010017 |  | The max length of region id must be less than or equal to 36 | Enter 1 to 36 characters for region id. |
| RMS.00010018 |  | region id is illegal | Specify a valid value for region id. |
| RMS.00010019 |  | The size of enterprise project array must be between 1 and 10 | Enter 1 to 10 enterprise projects. |
| RMS.00010020 |  | enterprise project is invalid | Specify a valid value for enterprise project. |
| RMS.00010021 |  | The max length of project id array must be between 1 and 10 | Enter 1 to 10 project IDs. |
| RMS.00010022 |  | The max length of project id must be less than or equal to 36 | Enter 1 to 36 characters for project id. |
| RMS.00010023 |  | project id is illegal | Specify a valid value for project id. |
| RMS.00010024 |  | The minimum value of limit must be greater than or equal to 1 | Specify a valid region. |
| RMS.00010025 |  | The maximum value of limit must be less than or equal to 200 | Specify a valid region. |
| RMS.00010026 |  | The minimum value of offset must be greater than or equal to 1 | Specify a valid value for offset. |
| RMS.00010027 |  | The maximum value of offset must be less than or equal to 1000 | Specify a valid value for offset. |
| RMS.00010028 |  | The number of tag keys must be between 1 and 5 | Enter 1 to 5 tag keys. |
| RMS.00010029 |  | The length of a tag key must be less than or equal to 36 | Enter 1 to 36 characters for tag key. |
| RMS.00010030 |  | The number of values in a tag key must be less than or equal to 5 | Specify a valid number of tag key values. |
| RMS.00010031 |  | The length of a tag value must be less than or equal to 43 | Enter 1 to 43 characters for tag value. |
| RMS.00010032 |  | Tag value is illegal | Specify a valid value for Tag value. |
| RMS.00010033 |  | Tag key is illegal | Specify a valid value for Tag key. |
| RMS.00010034 |  | marker is illegal | Specify a valid value for marker. |
| RMS.00010035 |  | The length of marker must be between 4 and 400 | Enter 4 to 400 characters for marker. |
| RMS.00010036 |  | The minimum value of limit must be greater than or equal to 1 | Check the request parameter |
| RMS.00010037 |  | The maximum value of limit must be less than or equal to 200 | Check the request parameter |
| RMS.00010038 |  | The minimum value of offset must be greater than or equal to 1 | Check the request parameter |
| RMS.00010039 |  | The maximum value of offset must be less than or equal to 1000 | Check the request parameter |
| RMS.00010040 |  | The max length of auth action must be less than or equal to 64 | Enter 1 to 64 characters for auth action. |
| RMS.00010041 |  | policy assignment id is illegal | Specify a valid value for policy assignment id. |
| RMS.00010042 |  | policy definition id is illegal | Specify a valid value for policy definition id. |
| RMS.00010043 |  | The max length of policy assignment id must be less than or equal to 36 | Enter 1 to 36 characters for policy assignment id. |
| RMS.00010044 |  | The max length of policy definition id must be less than or equal to 36 | Enter 1 to 36 characters for policy definition id. |
| RMS.00010045 |  | The max length of name must be less than or equal to 64 | Enter 1 to 64 characters for name. |
| RMS.00010046 |  | name is illegal | Specify a valid value for name. |
| RMS.00010047 |  | The max length of keyword must be less than or equal to 64 | Enter 1 to 64 characters for keyword. |
| RMS.00010048 |  | keyword is illegal | Specify a valid value for keyword. |
| RMS.00010049 |  | The max length of compliance state must be less than or equal to 16 | Enter 1 to 16 characters for compliance state. |
| RMS.00010050 |  | compliance state is illegal | Specify a valid value for compliance state. |
| RMS.00010051 |  | The max length of policy assignment state must be less than or equal to 16 | Enter 1 to 16 characters for policy assignment state. |
| RMS.00010052 |  | policy assignment state is illegal | Specify a valid value for policy assignment state. |
| RMS.00010006 |  | access denied | Check whether you have the required permissions. |
| RMS.INTERNAL.ERROR |  | Service internal error occurred | Try again later or contact customer service |
| RMS.00010053 |  | X-Language header is invalid | Check the request parameter |
| RMS.00010054 |  | The length of queryId must be less than or equal to 36 | Check the request parameter |
| RMS.00010055 |  | Query id is illegal | Check the request parameter |
| RMS.00010056 |  | The value of limit must be greater than or equal to 1 | Check the request parameter |
| RMS.00010057 |  | The value of limit must be less than or equal to 200 | Check the request parameter |
| RMS.00010058 |  | Marker is illegal | Check the request parameter |
| RMS.00010059 |  | The length of marker must be between 4 and 400 | Check the request parameter |
| RMS.00010060 |  | Incorrect resource query language | Check the request parameter |
| RMS.00010061 |  | Stored query name is illegal | Check the request parameter. |
| RMS.00010062 |  | The length of stored query name must be between 1 and 64 | Check the request parameter. |
| RMS.00010063 |  | ResourceQL is busy | Try again later |
| RMS.00010064 |  | Organization_id is illegal. | Check the request parameter. |
| RMS.00010065 |  | Organization_id length must be between 1 and 34. | Check the request parameter. |
| RMS.00010066 |  | Organization_policy_assignment_id is illegal. | Check the request parameter. |
| RMS.00010067 |  | Organization_policy_assignment_id length must be between 1 and 32. | Check the request parameter. |
| RMS.00010068 |  | Organization_policy_assignment_name is illegal. | Check the request parameter. |
| RMS.00010069 |  | Organization_policy_assignment_name must be between 0 and 64. | Check the request parameter. |
| RMS.00010070 |  | The aggregator is not found. | Check the request parameter. |
| RMS.00010071 |  | Aggregator_id is illegal. | Check the request parameter. |
| RMS.00010072 |  | Aggregator_id length must be between 1 and 32. | Check the request parameter. |
| RMS.00010073 |  | Authorized_account_id is illegal. | Check the request parameter. |
| RMS.00010074 |  | Authorized_account_id length must be between 1 and 36. | Check the request parameter. |
| RMS.00010075 |  | Requester_account_id is illegal. | Check the request parameter. |
| RMS.00010076 |  | Requester_account_id length must be between 1 and 36. | Check the request parameter. |
| RMS.00010077 |  | Aggregator_name is illegal. | Check the request parameter. |
| RMS.00010078 |  | Aggregator_name length must be between 1 and 64. | Check the request parameter. |
| RMS.00010079 |  | Incorrect IAM authentication information: Authorization header is missing. | Add the authentication header. |
| RMS.00010080 |  | Aggregator_update_status length must be between 1 and 16. | Check the request parameter. |
| RMS.00010081 |  | The maximum value of limit is 2000. | Check the request parameter. |
| RMS.00010082 |  | The number of aggregators exceed quota. | Delete useless aggregators. |
| RMS.00010083 |  | Conformance_pack_name is illegal. | Check the request parameter. |
| RMS.00010084 |  | Conformance_pack_name length must be between 1 and 64. | Check the request parameter. |
| RMS.00010085 |  | Conformance_pack_id is illegal. | Check the request parameter. |
| RMS.00010086 |  | Conformance_pack_id length must be between 1 and 36. | Check the request parameter. |
| RMS.00010087 |  | Template_key is illegal. | Check the request parameter. |
| RMS.00010088 |  | Template_key length must be between 1 and 128. | Check the request parameter. |
| RMS.00010089 |  | Template_id is illegal. | Check the request parameter. |
| RMS.00010090 |  | Template_id length must be between 1 and 36. | Check the request parameter. |
| RMS.00010091 |  | The tracker-config is not enabled. | Enable the tracker-config. |
| RMS.00010092 |  | The number of accounts operated by the aggregator exceeds the limit. | Please check if the maximum number of accounts added or removed within seven days exceeds 1000. |
| RMS.00010093 |  | Exceeded limit on organization aggregator operations. | Please check the number of organization aggregators created within a day. |
| RMS.00010101 |  | The maximum value of limit is 500. | Check the request parameter. |

