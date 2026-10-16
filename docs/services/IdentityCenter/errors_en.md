# IdentityCenter (IdentityCenter) Error Codes

This file is the model error code table for all operations of the service IdentityCenter. The "Common Error Codes" section of each operation document references this file.

| Error Code | HTTP Status | Description | Solution |
| --- | --- | --- | --- |
| IIC.400 |  | Request Failed | Modify the parameters by referring to the returned message and IIC interface documents, or contact technical support. |
| IIC.404 |  | The resource does not exist. | Check whether the resource exists. |
| IIC.1000 |  | does not have {0} permissions | Modify the parameters by referring to the returned message and IIC interface documents, or contact technical support. |
| IIC.1001 |  | The dependent API cannot be accessed. | MCheck whether you have required and dependent permissions. |
| IIC.1002 |  | domain id invalid | Please confirm if the parameters are valid. |
| IIC.1003 |  | Invalid request parameter. | Check whether the request parameter is correct. |
| IIC.1004 |  | Invalid request parameter. | Check whether the request parameter is correct. |
| IIC.1006 |  | Concurrency conflicts. Try again later. | Check whether the request parameters conflict and try again. |
| IIC.1007 |  | failed to modify | Modify the parameters by referring to the returned message and IIC interface documents, or contact technical support. |
| IIC.1204 |  | permission set already exists | Please confirm if the permission set already exists. |
| IIC.1205 |  | no such permission | Please confirm if the permission set already exists. |
| IIC.1206 |  | A permission set with a duplicate name exists | Please confirm if the permission set name already exists. |
| IIC.1207 |  | A policy with a duplicate name exists | Please confirm if the policy name is duplicate. |
| IIC.1209 |  | Organization operator exception | Modify the parameters by referring to the returned message and IIC interface documents, or contact technical support. |
| IIC.1210 |  | An associated account exists and cannot be deleted | Please cancel the association first |
| IIC.1211 |  | no such policy | Please confirm if the policy has been deleted. |
| IIC.1212 |  | no such request id | Modify the parameters by referring to the returned message and IIC interface documents, or contact technical support. |
| IIC.1214 |  | bad request for not registered region | Modify the parameters by referring to the returned message and IIC interface documents, or contact technical support. |
| IIC.1215 |  | only organizations administrator account can operate，please log in to the administrator account | Please confirm whether to use the organization administrator operation. |
| IIC.1216 |  | only can register one region | Please confirm if it has been registered in another region. |
| IIC.1217 |  | not found for http header:{0} | Please confirm if the request header is correct. |
| IIC.1218 |  | bad request for request proof | Modify the parameters by referring to the returned message and IIC interface documents, or contact technical support. |
| IIC.1219 |  | bad request for impersonate | Modify the parameters by referring to the returned message and IIC interface documents, or contact technical support. |
| IIC.1220 |  | bad request for create service linked agency | Modify the parameters by referring to the returned message and IIC interface documents, or contact technical support. |
| IIC.1221 |  | bad request for enable trust service | Modify the parameters by referring to the returned message and IIC interface documents, or contact technical support. |
| IIC.1222 |  | identity center region already exists | Please confirm if the IIC region is exist. |
| IIC.1223 |  | organizations service not provision | Please activate organizational services first. |
| IIC.1225 |  | authentication failed, because the permission set was not associated with the account | Modify the parameters by referring to the returned message and IIC interface documents, or contact technical support. |
| IIC.1227 |  | bad request for create identity store service | Modify the parameters by referring to the returned message and IIC interface documents, or contact technical support. |
| IIC.1228 |  | bad request for delete identity store service | Modify the parameters by referring to the returned message and IIC interface documents, or contact technical support. |
| IIC.1229 |  | no instance can be delete | Please confirm if the instance is correct. |
| IIC.1230 |  | bad request for delete service linked agency | Modify the parameters by referring to the returned message and IIC interface documents, or contact technical support. |
| IIC.1231 |  | failed to query the user group corresponding to the user | Modify the parameters by referring to the returned message and IIC interface documents, or contact technical support. |
| IIC.1236 |  | Invalid parameter. | Check whether the request parameter is valid. |
| IIC.1242 |  | please open the service instance first | please open the service instance first. |
| IIC.1243 |  | bad request for create agency | Modify the parameters by referring to the returned message and IIC interface documents, or contact technical support. |
| IIC.1244 |  | pdp5 check permission fail | Please confirm if the permission is correct. |
| IIC.1245 |  | only can register one instance | only can register one instance. |
| IIC.1246 |  | Policy does not exist with Id:{0} | Please confirm if the policy is correct. |
| IIC.1247 |  | pap5 for delete agency fail | Modify the parameters by referring to the returned message and IIC interface documents, or contact technical support. |
| IIC.1248 |  | pap5 for query agency fail | Modify the parameters by referring to the returned message and IIC interface documents, or contact technical support. |
| IIC.1249 |  | An associated account not exists and cannot be deleted | Please confirm if the account exists. |
| IIC.1250 |  | An associated user not exists and cannot be deleted | Please confirm if the user exists. |
| IIC.1252 |  | bad request for authorization header pattern | Modify the parameters by referring to the returned message and IIC interface documents, or contact technical support. |
| IIC.1253 |  | the region cannot be deleted when the instance exists | Please delete instance first |
| IIC.1254 |  | no registered region | Modify the parameters by referring to the returned message and IIC interface documents, or contact technical support. |
| IIC.1257 |  | Duplicate entity objects. | Check whether the data already exists. |
| IIC.1258 |  | The start time cannot be later than the end time. | Ensure that the start time is earlier than the end time. |
| IIC.1259 |  | The instance is not found | Modify the parameters by referring to the returned message and IIC interface documents, or contact technical support. |
| IIC.1260 |  | there was an internal server error | Modify the parameters by referring to the returned message and IIC interface documents, or contact technical support. |
| IIC.1261 |  | bad request list identityStore associations | Modify the parameters by referring to the returned message and IIC interface documents, or contact technical support. |
| IIC.1263 |  | not beta domainId | Please open the public beta first. |
| IIC.1264 |  | bad request of domain tags | Modify the parameters by referring to the returned message and IIC interface documents, or contact technical support. |
| IIC.1265 |  | Not found Http Header | Modify the parameters by referring to the returned message and IIC interface documents, or contact technical support. |
| IIC.1266 |  | Invalid HTTP request header. | Check whether the HTTP request header is valid. |
| IIC.1267 |  | 同步失败: 账号:{0}, 权限集:{1}, 失败原因:{2}. | Modify the parameters by referring to the returned message and IIC interface documents, or contact technical support. |
| IIC.1269 |  | fail request for assume with service principal | Modify the parameters by referring to the returned message and IIC interface documents, or contact technical support. |
| IIC.1270 |  | the alias can be modified only once | the alias can be modified only once. |
| IIC.1271 |  | the alias can be modified only once | The alias already exists, please use a different alias. |
| IIC.1272 |  | You do not have permission to enable or disable the service instance. | Check whether you have required permissions. |
| IIC.1273 |  | The identity source does not belong to the account. | Check whether the identity source belongs to the corresponding management account. |
| IIC.1274 |  | Account restricted. Operation not allowed. | Check whether the account is restricted. |
| IIC.1275 |  | The region is invalid or IAM Identity Center cannot be enabled in this region. | Check whether the region is valid. |
| IIC.1276 |  | Instance not found. | Check whether the request parameter is correct. |
| IIC.1277 |  | Failed to create the agency. | Check whether the request parameter is correct. |
| IIC.1278 |  | Failed to delete the agency. | Contact technical support. |
| IIC.1279 |  | Failed to query the policy. | Contact technical support. |
| IIC.1280 |  | Failed to query the agency. | Contact technical support. |
| IIC.1281 |  | Role ID {roleId} not found. | Check whether the role ID exists. |
| IIC.1282 |  | A conflict occurred during the service-linked agency creation. Try again later. | Check whether any conflicts occur during the service-linked agency creation and try again later. |
| IIC.1284 |  | An error occurred when IAM Identity Center consumes Organizations events. | Check whether the request parameter is correct. |
| IIC.1285 |  | Failed to create the custom policy. | Check whether the custom policy is correct. |
| IIC.1286 |  | Failed to update the custom policy. | Check whether the custom policy is correct. |
| IIC.1287 |  | Failed to delete the custom policy. | Contact technical support. |
| IIC.1290 |  | Authorization association not found. | Contact technical support. |
| IIC.1291 |  | The target account does not belong to the organization. | Check whether the target account is in the organization. |
| IIC.1293 |  | The size of the policy content exceeds the upper limit. | Check whether the policy content is too large. |

