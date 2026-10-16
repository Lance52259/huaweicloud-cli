# CFW (CFW) Error Codes

This file is the model error code table for all operations of the service CFW. The "Common Error Codes" section of each operation document references this file.

| Error Code | HTTP Status | Description | Solution |
| --- | --- | --- | --- |
| CFW.00109004 |  | http to external service error. | Try again later or contact technical support. |
| CFW.00400006 |  | clear rule hit count param error. | Please check and confirm whether the parameter value is legal. |
| CFW.00200005 |  | operation content does not exist. | contact technical support. |
| CFW.00700004 |  | create subnet error. | contact technical support. |
| CFW.00700003 |  | associated subnet conflict. | Please make sure that the created subnet does not overlap with the subnet segment under the existing vpc. |
| CFW.00700015 |  | Get VPC quotas error. | contact technical support. |
| CFW.00700016 |  | Vpc contain route table quota not enough. | Please delete the existing routing table under vpc. |
| CFW.00700002 |  | vpc not exist error. | Please check if vpc exists. |
| CFW.00700001 |  | er not exist error. | Please check if er exists. |
| CFW.00700007 |  | er attach vpc error. | contact technical support. |
| CFW.00700012 |  | change route error. | contact technical support. |
| CFW.00500002 |  | time range error. | contact technical support. |
| CFW.00500004 |  | time range error. | contact technical support. |
| CFW.00200026 |  | Long connection acl rules reach limit. | Please delete some long connection rules. |
| CFW.00200016 |  | instance status error. | contact technical support. |
| CFW.00200020 |  | added acl rules can't exceed 20. | Please reduce the number of added acl rules. |
| CFW.00200007 |  | name conflict. | please rename the name. |
| CFW.00200024 |  | Exceeded maximum quantity limit. | contact technical support. |
| CFW.00200028 |  | inconsistent address types. | Please make sure the address type is the same. |
| CFW.00400007 |  | ACL_RULE_TYPE_INCONSISTENT. | Make sure to add the same rule type. |
| CFW.00200032 |  | The engine does not support IPv6. | contact technical support. |
| CFW.00400008 |  | protect object doesn't exist. | contact technical support. |
| CFW.01100008 |  | Configurations cannot be delivered during cluster capacity expansion. | contact technical support. |
| CFW.00300001 |  | Parse command error. | contact technical support. |
| CFW.00800001 |  | An error occurred when querying from etcd. | contact technical support. |
| CFW.00800003 |  | An error occurred when save to etcd. | contact technical support. |
| CFW.00200025 |  | long connection acl rules time out of range. | Please make sure the long connection rule duration is from one second to a thousand days. |
| CFW.00400010 |  | not supported protocol for long connection. | Please make sure that the rule protocol belongs to TCP, UDP. |
| CFW.00800002 |  | An error occurred when deleting from etcd. | contact technical support. |
| CFW.00400002 |  | not need to operate. | contact technical support. |
| CFW.00200022 |  | all IP address segments is not allowed in black and white list. | Please specify the black and white list ip address segment. |
| CFW.00400011 |  | BLACK_WHITE_LIST_REPEAT. | Make sure to add a different black and white list. |
| CFW.00400013 |  | The number of blocklists or trustlists exceeds the maximum 2000. | Please delete some black and white lists. |
| CFW.00400012 |  | East west protection not existed,private Ip blackWhite list cannot be submitted. | Please add east-west protection. |
| CFW.00200036 |  | The network segment cannot be changed to a private network segment. | contact technical support. |
| CFW.00200023 |  | PARAM_UPGRADING_TASK_OUT_OF_RANGE. | contact technical support. |
| CFW.00200004 |  | can not delete for used. | contact technical support. |
| CFW.00200001 |  | empty param. | contact technical support. |
| CFW.00900030 |  | Global services reach limit. | Please delete some service items. |
| CFW.00400004 |  | item already exist. | Please delete some service items. |
| CFW.00600003 |  | HTTP response status code does not match. | contact technical support. |
| CFW.00200030 |  | address type is error. | contact technical support. |
| CFW.00900020 |  | Address groups exceed the maximum limit | Please delete some address groups. |
| CFW.00200110 |  | Can't operate basic defense | contact technical support. |

