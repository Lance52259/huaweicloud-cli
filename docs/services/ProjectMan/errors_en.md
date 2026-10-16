# ProjectMan (ProjectMan) Error Codes

This file is the model error code table for all operations of the service ProjectMan. The "Common Error Codes" section of each operation document references this file.

| Error Code | HTTP Status | Description | Solution |
| --- | --- | --- | --- |
| PM.02150010 |  | target user is not program member | Add the required users to the project space first |
| PM.02150301 |  | delete failed,role in use | Change the user in this role to another role first, and then delete |
| PM.02150302 |  | unmodified privileges | unmodified privileges |
| PM.02150303 |  | role is not exist | Verify request parameters |
| PM.02150304 |  | role name unavailable | Please set a new name |
| PM.02150305 |  | role conflict | Please set a new name |
| PM.02150404 |  | program not exist | program not exist |
| PM.02151001 |  | The program does not exist. | The program does not exist. |
| PM.02152001 |  | Parameter error. | Parameter error. |
| PM.02152002 |  | Undefined error. | Undefined error. |
| PM.02152003 |  | Invalid parameter names. | Invalid parameter names. |
| PM.02152004 |  | The program has not been archived. | The program has not been archived. |
| PM.02152005 |  | The project does not exist or has been deleted. | The project does not exist or has been deleted. |
| PM.02152006 |  | The program has not been watched. | The program has not been watched. |
| PM.02152007 |  | The program has been watched. | The program has been watched. |
| PM.02152008 |  | There are invalid users listed in the parameters for modifying the permissions to create programs. | There are invalid users listed in the parameters for modifying the permissions to create programs. |
| PM.02152009 |  | The program has been archived. | The program has been archived. |
| PM.02152010 |  | Project type is not allowed | Project type is not allowed |
| PM.02152011 |  | The project has been associated. | The project has been associated. |
| PM.02153001 |  | Access frequency is too high. Please try again later. | Access frequency is too high. Please try again later. |
| PM.02175006 |  | Invalid Parameter | Fix the error parameter and try again |
| PM.02175101 |  | Number of sub items exceeds the limitation | Delete some other sub items and try again, or create under other parent item |
| PM.02175103 |  | IR can not be modified. (Only IR with same source program and dst program, or accepted in dst program can be modified. This error could happen when editing or adding sub items) | Make sure the IR is in correct status and try again |
| PM.02175104 |  | Some IR can not be operated. (Some IR could not be found) | Make sure all the requested IR are exist and try again |
| PM.02175105 |  | Invalid parent. (This happends when batch creating sub IR with different parent, or the designated program of parent IR is different from source program of sub IR(s), or the specified parent IR has incorrect type) | Retry with correct request parameter |
| PM.02175106 |  | Sub IR can not have same source program and dst program | Create IR for other program |
| PM.02175111 |  | Can not delete parent IR with sub IR. | Delete sub IR first and retry deleting parent IR |
| PM.02175113 |  | Parent IR not exists | Create sub IR under correct parent IR |
| PM.02175114 |  | Parent IR is not in current program | Retry in designated program of parent IR |
| PM.02175115 |  | Missing edit permission of sub items when deleting parent IR | Apply for edit permission in projects of sub items and try again. |
| PM.02175200 |  | Missing required field | Request with required field |
| PM.02175201 |  | Invalid field value in payload. (If there's no reason in response, it is always caused by invalid data format, such as non milliseconds string for date/time field) | Retry with correct field value. |
| PM.02175202 |  | Plan start date is later than plan due date | Use correct plan start date / plan due date to try again |
| PM.10001002 |  | Invalid token. | Invalid token. |
| PM.10002006 |  | The name of the current tenant has been used. | The name of the current tenant has been used. |
| PM.10002010 |  | The description cannot exceed 500 characters. | The description cannot exceed 500 characters. |
| PM.10002011 |  | The name is incorrect. | The name is incorrect. |
| PM.10003002 |  | The current user has insufficient permissions. | The current user has insufficient permissions. |
| PM.10003003 |  | Invitation expired. | Invitation expired. |
| PM.10003004 |  | The review information does not exist. | The review information does not exist. |
| PM.10003005 |  | Label in use. | Label in use. |
| PM.10003006 |  | A maximum of 100 members can be added. | A maximum of 100 members can be added. |
| PM.10003007 |  | A maximum of 100 items can be added. | A maximum of 100 items can be added. |
| PM.10003008 |  | The role is not allowed. | The role is not allowed. |
| PM.10003009 |  | The creator can exit the project after transferring the project space. | The creator can exit the project after transferring the project space. |
| PM.10003010 |  | The member does not exist. | The member does not exist. |
| PM.10003011 |  | The number of project sets under a tenant cannot exceed 100. | The number of project sets under a tenant cannot exceed 100. |
| PM.10003014 |  | The invitation does not exist. | The invitation does not exist. |
| PM.10003015 |  | Only users of the same tenant can be added. | Only users of the same tenant can be added. |
| PM.10003016 |  | Failed to add the member. | Failed to add the member. |
| PM.02150401 |  | You do not have the permissions required to perform this operation | You do not have the permissions required to perform this operation |
| PM.10003012 |  | The user is a project space member and does not need to apply for it. | The user is a project space member and does not need to apply for it. |
| PM.02175005 |  | Resource not found | Make sure the requested resource is available. (Probably requested with wrong id, or the requested resource has been deleted) |
| PM.10003013 |  | The space to be added to the project already exists and is waiting for the administrator's approval. | The space to be added to the project already exists and is waiting for the administrator's approval. |

