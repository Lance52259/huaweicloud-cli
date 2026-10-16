# OptVerse (OptVerse) Error Codes

This file is the model error code table for all operations of the service OptVerse. The "Common Error Codes" section of each operation document references this file.

| Error Code | HTTP Status | Description | Solution |
| --- | --- | --- | --- |
| OptVerse.12030001 | 404 | The service type {0} not found. |  |
| OptVerse.12030002 | 404 | The number of concurrent requests for [{0}] exceeds the quota of resource [{0}]. |  |
| OptVerse.12030003 | 404 | User [{0}] does not exist in service [{1}]. |  |
| OptVerse.12070001 | 401 | Authenticate token failure. |  |
| OptVerse.12000001 | 500 | System error. no response. Please try again later or contact customer service. |  |
| OptVerse.12060001 | 400 | The bucket {0} does not exist, projectId: {1}. |  |
| OptVerse.12060002 | 400 | The object {0} does not exist, bucket: {1}, projectId: {2}. |  |
| OptVerse.12060003 | 400 | Failed to access OBS,bucket: {0}, object: {1}, projectId: {2}. |  |
| OptVerse.12060004 | 400 | Failed to create OBS client, projectId: {0}. |  |
| OptVerse.12060005 | 400 | File upload to OBS failed,bucket: {0}, object: {1}, filePath: {2}. |  |
| OptVerse.12060006 | 400 | obs mkdir failed, dir: {0} |  |
| OptVerse.12060007 | 400 | obs download failed, bucket: {0}, object: {1}, projectId: {2} |  |
| OptVerse.12080001 | 500 | The file {0} zip error  |  |
| OptVerse.12080002 | 400 | The file {0} unzip error  |  |
| OptVerse.12080003 | 400 | here is a directory structure in the compressed file, please provide a .tar.gz file that contains a single model file ,the file name is {0} |  |
| OptVerse.12020001 | 400 | The task {0} does not exist. |  |
| OptVerse.12020002 | 400 | The task type {0} does not exist. |  |
| OptVerse.12020003 | 400 | The task {0} has been finished. |  |
| OptVerse.12020004 | 400 | User [{0}] is not granted the permission to invoke service [{1}] |  |
| OptVerse.12020007 | 400 | Insufficient resources. |  |
| OptVerse.12020008 | 400 | User [{0}] exceeds the concurrent limit [{2}] of service [{1}]. |  |
| OptVerse.12050001 | 403 | The user does not have access rights, project id: {0}. |  |
| OptVerse.12050002 | 403 | The user unable to add access rights for others, project id: {0}.  |  |
| OptVerse.12050003 | 400 | Duplicate project id: {0}. |  |
| OptVerse.12050004 | 403 | User {0} has no permission to access the management page and cannot query the user access list..  |  |
| OptVerse.12050005 | 403 | The user agency not found,project id: {0}. |  |
| OptVerse.12050006 | 403 | The user agency role is not right,project id: {0}. |  |
| OptVerse.12050007 | 403 | The iam role name {0} not found,project id: {1}. |  |
| evolve.00150020 | 400 | The number of concurrently running tasks exceeds the quota. |  |
| evolve.01050001 | 400 | Algorithm project name {0} already exists. | Please change the name and try again. |
| evolve.01050002 | 400 | You don't have appropriate permission to modify public algorithm. |  |
| evolve.01050003 | 400 | Algorithm count exceeds limit. |  |
| evolve.01050004 | 400 | Algorithm id {0} does not exist. |  |
| evolve.01050005 | 400 | Evolve tasks exist, please delete tasks first. |  |
| evolve.01050006 | 400 | The operation cannot be performed by a non-creator. |  |
| evolve.01050007 | 400 | File has been modified by another user, please refresh and try again, content update time = {0} last update time = {1}. |  |
| evolve.01050008 | 400 | The operation cannot be performed by a non-creator. |  |
| evolve.01050009 | 400 | File edit size exceeds limit, request size {0}, max size {1}. |  |
| evolve.01050010 | 400 | Invalid zip file format. |  |
| evolve.01050012 | 400 | Function "{0}" does not exists in "{1}". |  |
| evolve.01050013 | 400 | Decode file error. |  |
| evolve.01050015 | 400 | Task name "{0}"already exists. |  |
| evolve.01050016 | 400 | only DRAFT task can be start. |  |
| evolve.01050017 | 400 | Read obs object io error. |  |
| evolve.01050018 | 400 | The specified agency does not exist. Please create the agency and grant necessary permissions first. |  |
| evolve.01050019 | 400 | The specified task does not exist or you don't have appropriate permission. |  |
| evolve.01050014 | 404 | OBS Object not found. |  |
| evolve.01050011 | 500 | Check function existence failed. |  |
| evolve.01050021 | 400 | he OBS file path {0} is invalid or is not permitted to access. |  |
| evolve.01050022 | 400 | The evolve parameter {0} is empty. |  |
| evolve.01050023 | 400 | Parameter build command is empty. | Please add the compilation command and retry. |
| oroas.02100001 | 400 | The number of existing services is [{0}], and the model cannot be deleted. | Please delete the associated services first before deleting the model. |
| oroas.02100002 | 400 | The current model service status is abnormal and running tasks is not allowed. | Please repair the model service to make it in running status. |
| eihealth.01100002 | 400 | The general research assistant only supports Common agent role and does not support other roles. | Please modify the agent type or agent role. |
| eihealth.01100003 | 400 | After enabling the deep research mode, other agent roles are not supported. | Please turn off deep research mode or modify the agent role. |
| eihealth.01100004 | 400 | Switching agent type is not supported in the same chat. | Please don't switch agent type, create a new conversation if necessary. |
| eihealth.01100005 | 400 | System vendor can not be deleted. | Please choose customized vendor. |
| eihealth.01100006 | 400 | Name of custom vendor has been existed. | Please check name of vendor. |
| eihealth.01100007 | 400 | The build-in model vendor is not allowed to create custom model. | Please create custom model vendor first. |
| eihealth.01100008 | 400 | Built-in model can not be updated or deleted. | Please reselect model. |
| eihealth.01100009 | 400 | Only gene agent support config embedding model. | Please reselect model. |
| eihealth.01100010 | 400 | Only supports configuring built-in embedding model. | Please select a built-in  embedding model. |
| eihealth.01100011 | 400 | Before configuring the model, please configure the model's authentication information. | please configure the model's authentication information. |
| eihealth.01100012 | 400 | The bioinformatics app is unavailable. | Please subscribe or  unfreeze to the bioinformatics app. |
| eihealth.01100013 | 400 | The models of the drug assistant and the gene assistant need to support function call. | Please select a model that supports function call. |
| eihealth.01100014 | 400 | The model service api is not supported. Please contact the operations team. | Please contact the operations team. |
| eihealth.01100015 | 400 | The artifact of the last stage has not been confirmed, publishing is not allowed. | Please confirm the artifact of the last stage before publishing. |
| eihealth.01100016 | 400 | The specified agent type does not support the publish operation. | Please use a supported agent type for publishing. |
| eihealth.01100001 | 409 | A knowledge repo [{0}] with the same name has already been created. | Please change the knowledge repo name. |

