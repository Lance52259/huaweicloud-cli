# WorkspaceApp (WorkspaceApp) Error Codes

This file is the model error code table for all operations of the service WorkspaceApp. The "Common Error Codes" section of each operation document references this file.

| Error Code | HTTP Status | Description | Solution |
| --- | --- | --- | --- |
| WKS.00050901 | 500 | The service encountered an internal error while processing the request. | Please contact the service provider for assistance. |
| WKS.00050902 | 503 | The service is now unavailable to process the request. | Please contact the service provider for assistance. |
| WKS.00051101 | 400 | The request message is invalid, failed to read http request. | Please check the modification request message and try to request again. |
| WKS.00051102 | 400 | The parameter passed in the request is invalid, {0}. | Please check to modify invalid parameters and try to request again |
| WKS.00051103 | 400 | The json parse failed, error message is ''{0}''. | Please check to modify invalid parse parameters and try to request again. |
| WKS.00051201 | 403 | Invalid token scope, token scope is not domain. | Use domain token and try to request again. |
| WKS.00051202 | 401 | The project_id in the request body is inconsistent with the project_id in the token | Please check and modify invalid parameters, try to request again |
| WKS.00051301 | 404 | This availability zone {0} not exists. | This availability zone is not exists. Please change another. |
| WKS.00051401 | 404 | Tenant information not found. | Please check if the tenant has been successfully provisioned and try to request again. |
| WKS.00051402 | 404 | Domain information is not configured. | Please configure the domain information first. After the configuration is successful, try to request again. |
| WKS.00051403 | 404 | Account''{0}'' does not exist | Check whether the account is wrong, modify and re-request |
| WKS.00051404 | 404 | User group''{0}'' does not exist | Check whether the account is wrong, modify and re-request |
| WKS.00051501 | 404 | The job ''{0}'' requested by the client was not found. | Please check and modify the job information ,try to request again. |
| WKS.00051502 | 409 | Operation not supported,the cloud application resources exist. | Make sure that the tenant does not have cloud application resources. |
| WKS.00051503 | 429 | Server is busy, please try again later | Please try again later or contact the administrator |
| WKS.00052101 | 409 | The order already exists. | The order already exists, please try again |
| WKS.00052102 | 400 | Insufficient quota. | Insufficient resource quota. Apply for capacity expansion. |
| WKS.00052103 | 404 | The product ''{0}'' not find.. | The product does not exist. Please change another product. |
| WKS.00052104 | 404 | This product has been sold out or abandon in the availabilityZone {0}. | The product has been sold out or abandon, Please select another one. |
| WKS.00052105 | 404 | Failed to query the quota. | The quotas does not exist. Please contact the administrator. |
| WKS.00052106 | 400 | The version of privacy statement to sign is not newest. | The version of privacy statement to sign is not newest. |
| WKS.00052107 | 400 | The order ''{0}'' not find. | Please contact the administrator. |
| WKS.00052108 | 400 | Failed to create order. | Please contact the administrator. |
| WKS.00052109 | 400 | DeH packages can be provisioned only on DeHs. | Change the package type or add DeH information.. |
| WKS.00081101 | 409 | The policy group name is conflict. | Please check to modify policy group name first and try to request again. |
| WKS.00081102 | 403 | This is a basic policy group,can't be deleted. | Please check to modify invalid parse parameters and try to request again. |
| WKS.00081103 | 404 | The policy template is not found, the group id is ''{0}''. | Please check to modify invalid parse parameters and try to request again. |
| WKS.00081104 | 404 | The policy group is not found, the group id is ''{0}''. | Please check to modify invalid parse parameters and try to request again. |
| WKS.00081105 | 403 | The number of policy groups exceeds the limit, limit {0}. | Please contact the administrator to increase the quota. |
| WKS.00121100 | 404 | The cloud application server group requested by the client was not found, and ''{0}'' is a non-existing cloud application server group. | Please check whether the requested cloud application server group exists. |
| WKS.00121101 | 409 | The cloud application server group image requested by the client is in conflict, and ''{0}'' is the conflicting cloud application server group. | Please check whether the requested cloud application server group image and instance have multiple versions, or the image and instance have different operating system versions. |
| WKS.00121102 | 403 | Please check that the requested marketplace image meets the requirements and try the request again. | Please check that the requested marketplace image meets the requirements and try the request again. |
| WKS.00121103 | 409 | There are undeleted instances under server group ''{0}''. | Please delete the instance under the server group first and try to request again. |
| WKS.00121104 | 404 | There are no instances under server group ''{0}''. | Please add instance to the server group first and try to request again. |
| WKS.00121105 | 409 | The server group requires the OS type of the mirror is: ''{0}'', but the OS type of the request mirror is ''{1}''. | Please use an image with the appropriate OS type and try requesting again. |
| WKS.00121106 | 409 | There are undissolved app group under server group ''{0}''. | Please unbind the app group under the server group first and try to request again. |
| WKS.00121107 | 400 | The number of server groups exceeds the limit, limit {0} | Please contact the administrator to increase the quota. |
| WKS.00121200 | 404 | The cloud application server requested by the client was not found, and ''{0}'' is a non-existing cloud application server. | Please check whether the requested cloud application server exists. |
| WKS.00121201 | 409 | The cloud application server {0} operation requested by the client is not supported. | Please check the requested cloud application server status. |
| WKS.00121203 | 500 | The cloud application server {0} requested by the client is failed to attach with users. | Please contact the service provider for assistance. |
| WKS.00121204 | 500 | The cloud application server {0} requested by the client is failed to detach with users. | Please contact the service provider for assistance. |
| WKS.00121205 | 500 | The cloud application server {0} requested by the client is failed to attach with apps. | Please contact the service provider for assistance. |
| WKS.00121206 | 404 | There are no volumes under the cloud application server {0} requested by the client. | Please contact the service provider for assistance. |
| WKS.00121207 | 500 | Rebuild server occur error. | Please contact the service provider for assistance. |
| WKS.00121208 | 409 | Server ''{0}'' must be shut down before cold migration. | Please shut down the server first and try to request again later. |
| WKS.00121209 | 404 | The server original image info does not exist. | Please contact the service provider for assistance. |
| WKS.00121210 | 404 | Please contact the service provider for assistance. | Please contact the service provider for assistance. |
| WKS.00121211 | 409 | Please contact the service provider for assistance. | Please contact the service provider for assistance. |
| WKS.00121212 | 404 | Organization unit(OU) ''{0}'' does not exist. | Please check OU and try to request again later.. |
| WKS.00121301 | 400 | The image requested by the client was not supported:{0} | Please other image and try to request again. |
| WKS.00121302 | 404 | Port information not found. | Please configure the domain information first. After the configuration is successful, try to request again. |
| WKS.00121303 | 404 | The client requested image ''{0}'' not found. | Please check and modify the image ID and try to request again. |
| WKS.00121304 | 404 | The subnet ''{0}'' requested by the client was not found. | Please check to modify invalid parameters and try to request again. |
| WKS.00121401 | 404 | Failed to query sid of vm instance. | Please check to modify invalid parameters and try to request again. |
| WKS.00121402 | 404 | The Policy information of server group ''{0}'' not found. | Please check to modify invalid parameters and try to request again. |
| WKS.00121403 | 404 | The subnet ''{0}'' associated with the server group was not found.. | Please check to modify invalid parameters and try to request again. |
| WKS.00121501 | 404 | The dss cluster ''{0}'' is not find. | Please check and modify the dss cluster id and try to request again. |
| WKS.00121502 | 404 | The availability zone of the dedicated storage pool does not match the input availability zone. | Please check and modify the availability zone and try to request again. |
| WKS.00121503 | 404 | The storage type and disk type of the dedicated distributed storage pool are inconsistent. | Please check and modify the storage type and try to request again. |
| WKS.00121601 | 401 | Missing {0} agency rights permission. | Add {0} rights for the current user and try to request again. |
| WKS.00121602 | 400 | The number of maxSession exceeds the sum of the number of paid sessions and the number of default sessions. | Check and modify session parameters and try again. |
| WKS.00121603 | 400 | Only pay-per-use computers in the server group are allowed to modify the number of paid sessions. | Check whether all the servers to be modified are on-demand. |
| WKS.00121604 | 400 | The number of payment sessions cannot be the same as the original value. | Check and modify session parameters and try again. |
| WKS.00121605 | 400 | TServers in the BUILD/DELETING/BUILD_FAIL state cannot exist in the server group. | Check the status of the servers in the server group. |
| WKS.00121606 | 400 | The number of server sessions in the server group is greater than the number of available sessions and cannot be changed. | Check and modify session parameters and try again. |
| WKS.00121607 | 404 | The corresponding session resource cannot be matched,session type is ''{0}''. | Check and modify session parameters and try again. |
| WKS.00121608 | 400 | The number of sessions exceeds the maximum,max extra session size is ''{0}''. | Check and modify session parameters and try again. |
| WKS.00121404 | 400 | Failed to modify the application type. The server group cannot be associated with any application group. | Check whether the server group is associated with the server group. If yes, unbind the server group and submit the request again. |
| WKS.00131100 | 404 | Application group does not exist. | Check whether the application group ID is wrong, modify and re-request. |
| WKS.00131101 | 409 | The application under the application group is not unpublished. | Please unpublish the application under the application group first, and then request again. |
| WKS.00131102 | 404 | The application group needs to be bound to the application server group first. | Please bind the application server group first, and then re-request. |
| WKS.00131103 | 409 | Application group '{0}' name already exists. | Please modify the application group name and re-request. |
| WKS.00131104 | 400 | The number of application groups exceeds the limit, limit {0}. | Please contact the administrator to increase the quota. |
| WKS.00131105 | 400 | In shared desktop mode, a server group can be associated with only one application group, The number of application groups bound to a server group is {0}. | Please unbind the original application group from the server group. |
| WKS.00131200 | 404 | Published application record does not exist. | Please Check whether the application ID is wrong, modify and re-request. |
| WKS.00131201 | 409 | An published application with the same name ''{0}'' exists in the application group.. | Please modify the application name and request again and re-request. |
| WKS.00131202 | 403 | The application is forbidden. | Please contact the administrator to change the application status. |
| WKS.00131203 | 403 | The number of application in the groups exceeds the limit, limit {0}.. | Please contact the administrator to increase the quota. |
| WKS.00131300 | 409 | The authorization mode of ''{0}'' is: application group authorization, which does not support adding an authorization account when publishing an application. | Please remove the authorized account in the request first, re-request, and then authorize the account according to the application group after the release is successful. |
| WKS.00131301 | 409 | The authorization mode of ''{0}'' is: application authorization, not supported: application group authorization. | Please publish the application under the application group first, and then authorize the application. |
| WKS.00131302 | 409 | The authorization mode of ''{0}'' is: application group authorization, not supported: application authorization. | Please select the application group where the application is located to authorize. |
| WKS.00131303 | 403 | The authorization record does not exist. | Please add authorization. |
| WKS.00131304 | 403 | The number of authorized users in the application group exceeds the limit, limit {0}. | Please contact the administrator to increase the quota. |
| WKS.00131501 | 409 | An application with the same name ''{0}'' exists in the application warehouse. | Please modify the application name and request again and re-request. |
| WKS.00131502 | 400 | The total number of apps stored in the application warehouse exceeds the limit, limit {0}. | Please contact the administrator to increase the quota for the number of applications stored in the application warehouse. |
| WKS.00131503 | 404 | The application warehouse obs bucket does not exist. | Please follow the prompts to create an obs bucket. |
| WKS.00131504 | 403 | The application warehouse obs bucket permission does not exist. | Please follow the prompts to create permissions for the obs bucket. |
| WKS.00211101 | 404 | The application''{0}'' does not exist | Check whether the application ID is wrong, modify and re-request |
| WKS.00211102 | 400 | The number of application exceeds the limit, limit:''{1}'' | Please contact the administrator |
| WKS.00211103 | 409 | Operation not supported, application''{0}'' is being installed | Please wait for the installation to complete before requesting again |
| WKS.00211104 | 409 | The authorization does not exist | Please contact the administrator to add authorization |
| WKS.00211105 | 409 | Application ''{0}'' does not support quiet installation | Check whether the application ID is wrong, modify and re-request |
| WKS.00211106 | 409 | Invalid application download link | Re-upload the application or set a valid download link, and then request again |
| WKS.00211107 | 409 | Application ''{0}'' is not authorized | Please contact the administrator to authorize app, and then request again |
| WKS.00211108 | 400 | Unsupported bucket, expected:''{0}'' actual:''{1}'' | Please check and modify parameter, try to request again |
| WKS.00211201 | 400 | The  application install job''{0}'' does not exist | Check whether the job ID is wrong, modify and re-request |
| WKS.00211202 | 409 | Retry not supported, only FAIL status jobs are supported, ''{0}'' actual status:''{1}'' | Check if the job status is legal |
| WKS.00211203 | 500 | Waiting for the application installation result to respond timeout | Please check the instance status, then reinstall |
| WKS.00211204 | 404 | Application install job aborted, no instances available | Please add an instance first and try again |
| WKS.00211205 | 429 | Too many installation tasks, please try again later | Please check the instance status, then reinstall |
| WKS.00211206 | 400 | The installation task was canceled, please try again later | The installation task was canceled, please try again later |
| WKS.00211301 | 400 | OBS operation param illegal:{0} | Please contact the administrator |
| WKS.00211302 | 401 | OBS operation failed:{0} | Please contact the administrator to add OBS permissions and try again later |
| WKS.00211303 | 404 | OBS operation failed, bucket''{0}'' does not exist | Please create the bucket , and then try again |
| WKS.00211304 | 404 | OBS operation failed, object''{0}'' does not exist | Please add bucket object, then try again |
| WKS.00211305 | 409 | OBS operation failed:{0} | Please try again later or contact the administrator |
| WKS.00211306 | 500 | OBS service error:{0} | Please try again later or contact the administrator |
| WKS.00211401 | 500 | The application installation failed:{0} | Please try again later or contact the administrator |
| WKS.00211402 | 500 | Instance connection timeout, please try again later or contact the administrator | Please try again later or contact the administrator |
| WKS.00211403 | 500 | Instance access fail, try again later or contact the administrator | Please try again later or contact the administrator |
| WKS.00211601 | 404 | Install application fail, the instance''{0}'' does not exist | Check whether the instance ID is wrong, modify and re-request |
| WKS.00211602 | 409 | Instance''{0}'' status is abnormal, only running instances are supported | Please check the instance status, and try again later |
| WKS.00211603 | 409 | Inconsistent operating system, application expects ''{0}'', instance is ''{1}'' | Please check whether the OS supported by the application is consistent with the OS type of the target instance |
| WKS.00211701 | 404 | Category''{0}'' does not exist | Check whether the category ID is wrong, modify and re-request |
| WKS.00211801 | 404 | The application rule does not exist | Confirm whether the application rule exists and try again |
| WKS.00211802 | 400 | The number of application rule exceeds the limit, limit:''{0}'' | Confirm whether the limit is exceeded and try again |
| WKS.00211803 | 403 | Script number reaches max num, can not create script, max script num: ''{0}'. | Try again after deleting script. |
| WKS.00211804 | 403 | Script name exists, create script failed. | Change the name of script. |
| WKS.00211805 | 404 | The script is not exist, scriptId : ''{0}''. | Reselect script. |
| WKS.00211806 | 404 | The resource is not exist, resourceId : ''{0}''. | Reselect resource. |
| WKS.00211807 | 400 | The parameter is invalid : ''{0}''. | Change the parameter. |
| WKS.00211808 | 500 | Failed to execute script or command. | Please try again later or contact the administrator |
| WKS.00211809 | 500 | Failed to query the result of the script or command. | Please try again later or contact the administrator |
| WKS.00211810 | 400 | The execution of script or command is canceled, please try again later. | Please try again later or contact the administrator |
| WKS.00211811 | 400 | AppCenterAgent need to be updated. | Update AppCenterAgent. |
| WKS.00211901 | 409 | Storage ''{0}'' is already in use | Please choose another storage and try requesting again. |
| WKS.00211902 | 404 | Storage ''{0}'' not found | Please check the request parameters and try to request again. |
| WKS.00211903 | 404 | Storage folder claim ''{0}'' not found. | Please check the request parameters and try to request again. |
| WKS.00211904 | 403 | Associated storage folder claim exists, not allowed to delete the storage ''{0}''. | Please delete the associated storage folder claim first, and try to request again. |
| WKS.00211905 | 403 | Associated storage attachment exists, not allowed to delete the storage folder claim ''{0}''. | Please delete the associated storage attachment first, and try to request again. |
| WKS.00211906 | 403 | Unsupported operation, user storage claim ''{0}''. | Please try again later or contact the administrator. |
| WKS.00211907 | 403 | Direct assignment of associated attachment for user storage claims is not supported. | Please choose other storage claims and try to request again. |
| WKS.00211908 | 409 | Storage folder claim ''{0}'' is already in use. | Please check the request parameters and try to request again. |
| WKS.00211909 | 409 | The number of [{0}] storage folders for ''{1}'' exceeds the limit, limit {2}. | Please contact the administrator |
| WKS.00212001 | 404 | Storage policy statement ''{0}'' not found. | Please modify the request parameters and try to request again. |
| WKS.00212101 | 400 | SFS operation param illegal:{0}. | Please contact the administrator. |
| WKS.00212102 | 401 | SFS operation failed, user authorization error:{0}. | Please authorize the bucket, then try again. |
| WKS.00212103 | 404 | SFS operation failed, bucket''{0}'' does not exist. | Please create the bucket , and then try again. |
| WKS.00212104 | 404 | SFS operation failed, object''{0}'' does not exist. | Please add bucket object, then try again. |
| WKS.00212105 | 409 | SFS operation failed:{0}. | Please try again later or contact the administrator. |
| WKS.00212106 | 500 | SFS service error:{0}. | Please try again later or contact the administrator. |
| WKS.00131505 | 404 | The obs object in the application repository does not exist. | Create an obs object as prompted. |

