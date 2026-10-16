# eiHealth (eiHealth) Error Codes

This file is the model error code table for all operations of the service eiHealth. The "Common Error Codes" section of each operation document references this file.

| Error Code | HTTP Status | Description | Solution |
| --- | --- | --- | --- |
| eihealth.01000007 | 400 | Invalid parameter. | Ensure that the entered parameter is valid. |
| eihealth.01000008 | 400 | Required parameter {0} is not present. | Check whether the parameter is provided. |
| eihealth.01000009 | 400 | Incorrect value type for parameter: {0}. | Enter a correct parameter type. |
| eihealth.01000010 | 400 | The parameter format is incorrect. | Check whether the request message is right. |
| eihealth.01000014 | 400 | Request method not supported | Check whether the request method is right. |
| eihealth.01000020 | 400 | The project {0} unavailable. | Check project status. |
| eihealth.01000026 | 400 | The length of {0} is {1}. It must be between {2} to {3} characters. |  |
| eihealth.01000028 | 400 | The size of the list {0} is {1}. It must be between {2} to {3}. |  |
| eihealth.01000030 | 400 | The value of {0} must be between {1} to {2} |  |
| eihealth.01000031 | 400 | The value of {0} cannot be empty. |  |
| eihealth.01000032 | 400 | Invalid parameter: {0}. It does not match the regulations. |  |
| eihealth.01000035 | 400 | Create notebook failed: flavor sold out. |  |
| eihealth.01000039 | 400 | Invalid path: {0} |  |
| eihealth.01000040 | 400 | Invalid parameter: {0}. Unsupported value: {1} | Please check if the value is supported. |
| eihealth.01000041 | 400 | Accept media type does not match the media type of reponse | Please check  header: accept in request |
| eihealth.01000042 | 400 | Requried upload file is not set. | Please check if the upload file is set in your form data of request. |
| eihealth.01000043 | 400 | Content-Type of your request is not supported |  |
| eihealth.01000045 | 400 | The from_time should be smaller than the to_time. | Please re-enter the query from_time and to_time. |
| eihealth.01000046 | 400 | Current state {0} does not support {1} operation. | The operation is not supported in the current state, please postpone the operation. |
| eihealth.01000049 | 400 | Do not support to delete pre-paid resource. | Please unscribe pre-paid resource. |
| eihealth.01000050 | 400 | The data path is too long. | Please make sure the total length of the data path does not exceed 1024. |
| eihealth.01000051 | 400 | Invalid label. Label {0} is not supported. | Please check the label is valid. |
| eihealth.01000053 | 400 | The directory structure is too deep. | Please make sure the directory level is no more than 45 levels. |
| eihealth.01000054 | 400 | The path is invalid. | Check that the path is valid. |
| eihealth.01000057 | 400 | Vendor of platform is not set. | Please set the vendor of platform first. |
| eihealth.01000060 | 400 | Incorrect verification code. | Please check your vierfication code is right. |
| eihealth.01000061 | 400 | Other resources are being purchased, Please try again later. | Please try again later. |
| eihealth.01000063 | 400 | Obtain the verification code again. | Obtain the verification code again. |
| eihealth.01000066 | 400 | The IAM user has been added to 10 groups. Cannot be added to a new group. | Please make sure the IAM user added less than 8 groups. |
| eihealth.01010022 | 400 | password cannnot be null |  |
| eihealth.01010027 | 400 | The country/region code and phone number must exist at the same time. |  |
| eihealth.01010028 | 400 | Weak passwords cannot be used. |  |
| eihealth.01010029 | 400 | The password cannot contain a phone number or email address. |  |
| eihealth.01010030 | 400 | The password cannot equals the username or the reverse of the username. |  |
| eihealth.01010033 | 400 | The user is in the unavailable state. |  |
| eihealth.01010034 | 400 | The username has been used. |  |
| eihealth.01010035 | 400 | The username has been used in IAM. |  |
| eihealth.01010037 | 400 | Failed to delete the user because the user owns projects. Please contact the administrator. |  |
| eihealth.01010041 | 400 | The user cannot be deleted on the username. This user has user_id. |  |
| eihealth.01010044 | 400 | Insufficient IAM user quota. |  |
| eihealth.01010045 | 400 | Incorrect email configuration. |  |
| eihealth.01010046 | 400 | The new password is not allowed. |  |
| eihealth.01010047 | 400 | The mobile number or email address is already used. |  |
| eihealth.01010048 | 400 | Incorrect verification code. |  |
| eihealth.01010049 | 400 | The quantity of resources exceeds the quota limit. |  |
| eihealth.01010050 | 400 | Invalid user name |  |
| eihealth.01010051 | 400 | Invalid email address. |  |
| eihealth.01010052 | 400 | This email address has been used |  |
| eihealth.01010053 | 400 | Invalid phone number. |  |
| eihealth.01010054 | 400 | This phone number has been used |  |
| eihealth.01010055 | 400 | Invalid password. Please check your IAM password policy. |  |
| eihealth.01010056 | 400 | The new password cannot be same as the history password. | Please change another password which has not been used before. |
| eihealth.01010057 | 400 | The original password is incorrect. |  |
| eihealth.01010058 | 400 | Please check the country code and mobile phone number, they must exist together. |  |
| eihealth.01010060 | 400 | Not authorized to create or delete labels. Please contact the administrator. |  |
| eihealth.01010063 | 400 | Could not find the corresponding bound device information. |  |
| eihealth.01010064 | 400 | The status of the performance resource does not allow updating the job quota and scheduling status. | Please check the status of performance resource. |
| eihealth.01010065 | 400 | Archive to this region is not supported. Select another region. |  |
| eihealth.01010067 | 400 | There are still running jobs on the performance resource, so it is not allowed to be deleted; |  |
| eihealth.01010068 | 400 | The parameter for {0} is more than max node count. | Please modify the parameter. |
| eihealth.01010069 | 400 | the {0} spec resource is sold out. | Please select other reource spec. |
| eihealth.01010070 | 400 | No available az. | Please try later. |
| eihealth.01010071 | 400 | No node specification matches the resource. | Please try later or select other node specification. |
| eihealth.01020001 | 400 | Project {0} already exists. | Please use other name to create project. |
| eihealth.01020003 | 400 | The status of project {0} is initial and cannot be updated. | Please try to recreate the project before updating. |
| eihealth.01020006 | 400 | Project deletion not allowed. Only inactive or initial projects can be deleted. | Please update the project to initial status before delete it. |
| eihealth.01020007 | 400 | The number of project tags cannot exceed 5. | Please delete useless tags before adding. |
| eihealth.01020008 | 400 | The user does not exist or is unavailable. | Please check whether the user Id is correct. |
| eihealth.01020009 | 400 | You do not have permission to delete projects. | Please contact the owner to delete the project. |
| eihealth.01020010 | 400 | Failed to transfer project {0} to user {1}. | Please check whether the project status is inactive or active. |
| eihealth.01020011 | 400 | You do not have permission to transfer projects. | Please contact the owner to transfer the project. |
| eihealth.01020012 | 400 | Projects can only be transferred to administrators. | Please update the user's role as an administrator before transferring the project. |
| eihealth.01020013 | 400 | The project owner cannot be updated or removed. | Please check whether the user ID is correct. |
| eihealth.01020015 | 400 | Only inactive projects can update to to_be_deleted status. | Please freeze the project before deleting it. |
| eihealth.01020016 | 400 | Only the owner of project can delete, restore, freeze and unfreeze project or setting if it is core project. | Please contact the owner to operate. |
| eihealth.01020017 | 400 | An error occurred when deleting the image or version. The image or version is being used by other projects: {0}. | Please wait for other items to be used up before deleting the image. |
| eihealth.01020021 | 400 | Subscribed images cannot be updated or imported. | Please check whether the image ID is correct. |
| eihealth.01020024 | 400 | Virtual drug screening is currently available only to whitelisted users. | Please contact the administrator. |
| eihealth.01020025 | 400 | The number of receptor protein input files cannot exceed 97. | Please select new receptor protein input files. |
| eihealth.01020026 | 400 | When a custom workflow is used to create a study job, the template ID cannot be empty. | Please select suitable database template. |
| eihealth.01020027 | 400 | When a built-in workflow is used to create a study job, the template ID must be empty. | Please re-select the workflow or enter the template ID information. |
| eihealth.01020028 | 400 | Duplicate user ids are included. | Please check that if duplicate user ids are included. |
| eihealth.01020029 | 400 | Invalid user id: {0}. | Please check that user_id is correct. |
| eihealth.01020030 | 400 | The name {0} of the receptor protein input file does not match the database template column name rule. | Please select new receptor protein input files or rename file. |
| eihealth.01020031 | 400 | Duplicate image tags are included. | Please check that if duplicate image tags are included. |
| eihealth.01020033 | 400 | The number of label page cannot exceed 5. | Please delete useless label page before adding. |
| eihealth.01020034 | 400 | The list parameter {0} contains invalid values {1}. | Please check whether the parameter value of the tag list is legal. |
| eihealth.01020036 | 400 | data event for tracker must have WRITE. | data event for tracker must have WRITE. |
| eihealth.01020037 | 400 | The path is invalid. | Check that the path is valid. |
| eihealth.01020040 | 400 | The core project can not change to non-core project. | The core project can not change to non-core project. |
| eihealth.01020042 | 400 | The storage capacity limit must not be less than the current project capacity | Please increase the storage quota |
| eihealth.01020044 | 400 | The value of storage quota must be between 1GB to 10PB. | Please modify the storage quota. |
| eihealth.01020046 | 400 | Import or subscribed image cannot be published. | Please choose private image in your project |
| eihealth.01020059 | 400 | Data from 6 months ago cannot be queried. | Please re-enter the query form time. |
| eihealth.01030002 | 400 | The folder already exists. | Please make sure that the folder you want to create already exists. |
| eihealth.01030013 | 400 | The file to be uploaded is too large. | Please select a file less than 10MB to upload again. |
| eihealth.01030014 | 400 | The data path is too long. | Please make sure the total length of the data path does not exceed 1024. |
| eihealth.01030017 | 400 | The directory structure is too deep. | Please make sure the directory level is no more than 45 levels. |
| eihealth.01030018 | 400 | Quote data is too much. | Please make sure no more than 10 files/directories are referenced at a time. |
| eihealth.01030019 | 400 | The list contains an invalid path. | Make sure the list contains invalid paths. |
| eihealth.01030021 | 400 | A maximum of 10 data records can be selected. | Please do not select more than ten data points. |
| eihealth.01030022 | 400 | Invalidate folder path. | Check that the path points to the correct directory. |
| eihealth.01030023 | 400 | The path is invalid. | Check that the path is valid. |
| eihealth.01030024 | 400 | Data job of the current status cannot be deleted. | Please check the data job status. |
| eihealth.01030025 | 400 | Data job of the current status cannot be retried. | Please check the data job status. |
| eihealth.01030026 | 400 | Data job of the current status cannot be canceled. | Please check the data job status. |
| eihealth.01030032 | 400 | No computing resources are available. Please purchase them first. | No computing resources are available. Please purchase them first. |
| eihealth.01030033 | 400 | Only data within the same project can be archived. | Only data within the same project can be archived. |
| eihealth.01030038 | 400 | Large files cannot be previewed. | Large files cannot be previewed. |
| eihealth.01030039 | 400 | The storage type is not supported. | Please choose other storage type. |
| eihealth.01030040 | 400 | Data job of this type cannot be retried. | Please create another job. |
| eihealth.01040001 | 400 | Invalid template content. |  |
| eihealth.01040002 | 400 | Duplicate columns are not allowed. |  |
| eihealth.01040003 | 400 | Nullable cannot be set for columns that are set as primary keys. |  |
| eihealth.01040004 | 400 | The uploaded template cannot be empty. |  |
| eihealth.01040005 | 400 | The template file name extension can only be yaml or yml. |  |
| eihealth.01040007 | 400 | Cannot reference or import resource from your own project. |  |
| eihealth.01040008 | 400 | Duplicate templates are selected for importing. |  |
| eihealth.01040010 | 400 | Template {0} is an imported one. It cannot be imported to other projects. |  |
| eihealth.01040011 | 400 | Invalid template file name. |  |
| eihealth.01040012 | 400 | Built-in templates cannot be deleted. |  |
| eihealth.01040014 | 400 | Built-in template {0} cannot be imported. |  |
| eihealth.01040015 | 400 | The number of columns set as primary keys cannot exceed 10. |  |
| eihealth.01040016 | 400 | Operations on built-in databases are not allowed. |  |
| eihealth.01040017 | 400 | The number of searchable columns cannot exceed 10. |  |
| eihealth.01040018 | 400 | Built-in database {0} cannot be referenced. |  |
| eihealth.01040020 | 400 | Duplicate databases are selected for referencing. |  |
| eihealth.01040021 | 400 | Referenced database {0} cannot be referenced in another project. |  |
| eihealth.01040022 | 400 | Data cannot be imported to a referenced database. |  |
| eihealth.01040023 | 400 | You are not authorized to access file {0}. |  |
| eihealth.01040024 | 400 | The file path does not support directory {0}. |  |
| eihealth.01040025 | 400 | Invalid query criteria. |  |
| eihealth.01040026 | 400 | Column {0} is not searchable. |  |
| eihealth.01040027 | 400 | Column {0} cannot be searched using operator {1}. |  |
| eihealth.01040028 | 400 | Column {0} does not support query value {1}. |  |
| eihealth.01040029 | 400 | Unsupported file: {0}. Only TXT, CSV, and VCF files are supported. |  |
| eihealth.01040030 | 400 | The sorting field does not exist in the database. |  |
| eihealth.01040031 | 400 | Duplicate file paths are included. |  |
| eihealth.01040032 | 400 | The template is being used by a database. It cannot be deleted. |  |
| eihealth.01040033 | 400 | The column name {0} conflicts with an SQL keyword. Please change it. |  |
| eihealth.01040034 | 400 | File should be set when uploading template. |  |
| eihealth.01040035 | 400 | Number of values splitted by delimiter exceed number of columns. |  |
| eihealth.01040036 | 400 | Size of template file cannot exceed 10M | Please check the size of template. |
| eihealth.01040038 | 400 | The number of columns set as unique keys cannot exceed 10. |  |
| eihealth.01040039 | 400 | Modification on quoted databases are not allowed. | Please check if the database is quoted from other project. |
| eihealth.01040040 | 400 | Data in column {0} cannot be modified. |  |
| eihealth.01040041 | 400 | Invalid input data. | Please check input data syntax. |
| eihealth.01040042 | 400 | Column {0} cannot be empty. | Please check the column is nullable. |
| eihealth.01040043 | 400 | Value {0} does not match type of column {1}. | Please check input data syntax. |
| eihealth.01040044 | 400 | Key ({0})=({1}) already exists. | Please check if primary keys and unique keys are duplicated. |
| eihealth.01040045 | 400 | Auto job column is invalid. The type of column should be String and it cannot be primary key. | Please check if the column type and if it is primary key. |
| eihealth.01040046 | 400 | Column {0} does not exist. | Check whether the input parameter column exists. |
| eihealth.01040047 | 400 | The quantity of columns created by auto job cannot exceed 5. | Please choose exist column or choose other database. |
| eihealth.01050005 | 400 | The app's name and version cannot be updated. |  |
| eihealth.01050006 | 400 | Unable to update the subscribed app {0}. |  |
| eihealth.01050007 | 400 | The asset type is not an app. |  |
| eihealth.01050008 | 400 | The app {0}:{1} has already been subscribed. |  |
| eihealth.01050009 | 400 | The enum value {0} does not exist in the enum list. |  |
| eihealth.01050010 | 400 | The app parameter {0} does not support multiple values. |  |
| eihealth.01050011 | 400 | The app is being used by a workflow. You cannot update the quantities and types of the app's input and output parameters. |  |
| eihealth.01050013 | 400 | The app is used by workflow {0} and cannot be deleted. |  |
| eihealth.01050014 | 400 | The image {0} does not match the CPU type {1}. |  |
| eihealth.01050015 | 400 | The app's command field contains high-risk command. |  |
| eihealth.01050016 | 400 | The currently used asset {0} status is not available. |  |
| eihealth.01050018 | 400 | The app commands contain unknown parameters: {0}. |  |
| eihealth.01050100 | 400 | There is a loop in the workflow. |  |
| eihealth.01050101 | 400 | The variable references nest more than {0} times, exceeding the maximum loop limit. |  |
| eihealth.01050104 | 400 | The workflow's name and version cannot be updated. |  |
| eihealth.01050105 | 400 | Unable to update the subscribed workflow {0}. |  |
| eihealth.01050106 | 400 | The asset type is not a workflow. |  |
| eihealth.01050107 | 400 | The workflow {0}:{1} has been subscribed. |  |
| eihealth.01050108 | 400 | The workflow {0} has been subscribed. It cannot be imported. |  |
| eihealth.01050109 | 400 | The workflow {0} is already imported. It cannot be imported again. |  |
| eihealth.01050112 | 400 | The name of task {0} input parameter {1} does not exist in the app {2} |  |
| eihealth.01050114 | 400 | The value of workflow parameter {0} in task {1} is not a valid reference parameter. |  |
| eihealth.01050115 | 400 | The value of workflow concurrent parameter {0} in task {1} is inconsistent with the number of elements of reference parameter. |  |
| eihealth.01050116 | 400 | The name of task {0} input parameter {1} is a reference parameter, Multiple parameter values exist | Check whether the input parameters of the subtask are correct. |
| eihealth.01050117 | 400 | Can not publish the workflow which task list is empty. |  |
| eihealth.01050200 | 400 | There are no tasks in workflow {0}. |  |
| eihealth.01050201 | 400 | The required input parameter {0} cannot be empty for job creation. |  |
| eihealth.01050203 | 400 | When creating a job, the task_name {0} does not exist in the workflow {1}. |  |
| eihealth.01050205 | 400 | Resources of the {0} type are unavailable to support task {2} of the {1} type. |  |
| eihealth.01050206 | 400 | The flavor {0} is not supported for the task {1}. The flavor cannot exceed {2}. |  |
| eihealth.01050207 | 400 | The current job status is {0}. The job cannot be retried. |  |
| eihealth.01050208 | 400 | The current job status is {0}. The job cannot be canceled. |  |
| eihealth.01050209 | 400 | The job {0} has been garbage collected. It cannot be retried. |  |
| eihealth.01050210 | 400 | Failed to cancel the job. Refresh the page and try again. |  |
| eihealth.01050211 | 400 | The I/O accelerated instance is unavailable. |  |
| eihealth.01050212 | 400 | The I/O accelerated instance {0} does not exist. |  |
| eihealth.01050213 | 400 | The job {0} is running and cannot be deleted. |  |
| eihealth.01050214 | 400 | Job {0} excute quota is: {1}, currently is overrun, please contact the administrator. |  |
| eihealth.01050215 | 400 | {0} resource quota exceeds: {1}, run job needs {2}, currently already used {3}. Please adjust the job resource usage or contact the administrator. |  |
| eihealth.01050216 | 400 | There are no node has copy-in label. Please turn to the system label setting page to set. | Please turn to the system label setting page to set. |
| eihealth.01050217 | 400 | Space usage or job expected space usage of current I/O accelerated instance has reached threshold. Please choose other available instance. |  |
| eihealth.01050218 | 400 | Retrying job is not suppoprted because job will be garbage collected right after finish. |  |
| eihealth.01050219 | 400 | Number of jobs waiting for current IO accelerated instance has reached threshold. Please choose other available instance. | Choose another available IO accelerate instance. |
| eihealth.01050220 | 400 | No IO accelerated instances are available currently; | Please contact the administrator. |
| eihealth.01050221 | 400 | The task input parameters must be no more than 4096 characters. | Please reduce the number of characters of task input parameters. |
| eihealth.01050223 | 400 | The current job status is {0}. The job cannot be updated parameters. |  |
| eihealth.01050224 | 400 | No sfs turbo available for job or no available quota for sfs. | Please choose an available sfs turbo or increase the job quota of the available sfs turbo. |
| eihealth.01050225 | 400 | The job contains I/O accelerated task: {0}. It is not allowed to modify FILE or DIRECTORY type  parameter in this task; | Please check if FILE or DIRECTORY type  parameters are modified. |
| eihealth.01050226 | 400 | It is not allowed to modify the reference parameter value in the job, also not allowed to modify the parameter value to other references. |  |
| eihealth.01050227 | 400 | The job contains tasks that are still running. Please force cancel and try again later. | The job contains tasks that are still running. Please force cancel and try again later. |
| eihealth.01050301 | 400 | The OBS file path {0} is invalid. |  |
| eihealth.01050302 | 400 | The database is used by autoJob {0}, can not be used again. |  |
| eihealth.01050303 | 400 | The column {0} type for {1} should be string. |  |
| eihealth.01050305 | 400 | The autojob status update column can not used in {0}. |  |
| eihealth.01050306 | 400 | The trigger mode {0} does not adapt column type. |  |
| eihealth.01050308 | 400 | The name, data table, workflow name and job status column of the autojob cannot be updated; |  |
| eihealth.01050309 | 400 | The autojob {0} is running and cannot be updated or deleted. |  |
| eihealth.01050310 | 400 | The current autojob status is {0}. The autojob cannot be started. |  |
| eihealth.01050311 | 400 | The current autojob status is {0}. The autojob cannot be stoped. |  |
| eihealth.01050312 | 400 | The trigger value {0} does not adapt column type. |  |
| eihealth.01050314 | 400 | The column {0} for {1} should be searchable. |  |
| eihealth.01050315 | 400 | The column {0} for {1} can not be primary. |  |
| eihealth.01050316 | 400 | The quantity of columns created by auto job cannot exceed 5. | Please choose exist column or choose other database. |
| eihealth.01050317 | 400 | The column name {0} for {1} already existed in database. |  |
| eihealth.01050501 | 400 | The list parameter {0} is empty. |  |
| eihealth.01050502 | 400 | The list parameter {0} contains duplicate values. |  |
| eihealth.01050503 | 400 | The list parameter {0} contains {1} values. This number must be between {2} and {3}. |  |
| eihealth.01050504 | 400 | At least one value in the list parameter {0} exceeds the maximum length ({1} characters). |  |
| eihealth.01050505 | 400 | The list parameter {0} contains invalid values. |  |
| eihealth.01050506 | 400 | The source project ID cannot be the same as the target project ID. |  |
| eihealth.01050508 | 400 | The image name or version is too long. | Please reduce the number of characters in the image name or version. |
| eihealth.01060004 | 400 | Notebook of the current status cannot be started. |  |
| eihealth.01060005 | 400 | Notebook of the current status cannot be stopped. |  |
| eihealth.01060006 | 400 | Notebook of the current status cannot be deleted. |  |
| eihealth.01060007 | 400 | Failed to obtain the token because the notebook is not running. |  |
| eihealth.01060010 | 400 | The notebook image does not exist. | Check the organization, name, and version of the image. |
| eihealth.01060013 | 400 | Authentication failed for the OBS storage path: {0}. |  |
| eihealth.01060014 | 400 | The image name or version is too long. | Please reduce the number of characters in the image name or version. |
| eihealth.01060015 | 400 | The currently used asset {0} status is not available. | Check whether the asset has been offline. |
| eihealth.01080004 | 400 | Each user can only favorite a maximum of 50 assets. | Check  the number of  the stared assets. |
| eihealth.01080005 | 400 | Vendor of platform is not set. | Please contact administrator to set vendor of platform |
| eihealth.01080008 | 400 | Asset on current status cannot be operated. | Please check the status of current version. |
| eihealth.01090001 | 400 | The nextflow workflow file cannot be none. |  |
| eihealth.01090002 | 400 | The nextflow workflow cannot be empty. |  |
| eihealth.01090003 | 400 | The size of the nextflow process file is too large. |  |
| eihealth.01090004 | 400 | Invalid nextflow file name. |  |
| eihealth.01090005 | 400 | The nextflow parameter file is too large. |  |
| eihealth.01090006 | 400 | The parameter: {0} cannot be empty when it is set to mandatory. |  |
| eihealth.01090007 | 400 | The number of nextflow parameters exceeds the upper limit. |  |
| eihealth.01090008 | 400 | The format of the compressed file in the nextflow process is incorrect. |  |
| eihealth.01090009 | 400 | The size of a decompressed nextflow process file exceeds the upper limit. |  |
| eihealth.01090010 | 400 | The format of the nextflow process parameter file is incorrect. |  |
| eihealth.01090011 | 400 | Failed to obtain the package corresponding to the Nextflow version. |  |
| eihealth.01090012 | 400 | The job of the nextflow is not stoppable. |  |
| eihealth.01090013 | 400 | The job of the nextflow is not deletable. |  |
| eihealth.01090014 | 400 | The format of the OBS path corresponding to the nextflow process parameter file is incorrect or the permission verification fails. |  |
| eihealth.01090015 | 400 | The job of the nextflow is not retryable. |  |
| eihealth.01090016 | 400 | Nextflow has been installed. |  |
| eihealth.01090017 | 400 | Required file parameters are missing. |  |
| eihealth.01090018 | 400 | Select a version or upload a file. |  |
| eihealth.01090019 | 400 | The file name is too long.  |  |
| eihealth.01090021 | 400 | Invalid nextflow params file name. |  |
| eihealth.01100001 | 400 | The running or waiting job is not deletable. | Please check whether the drug job is in the completed state |
| eihealth.01100002 | 400 | The job of the drug is not cancellable. | Please check whether the drug job is in the waiting state |
| eihealth.01100003 | 400 | At least one strong constraint or one weak constraint exists | Please check for strong or weak constraints |
| eihealth.01100004 | 400 | The file path {0} is invalid. | Please check that the file path is valid. |
| eihealth.01100007 | 400 | Only finished model can be set up for sharing. | Check status of model. |
| eihealth.01100010 | 400 | Please enter a molecular expression or upload a molecule file. | Please enter a molecular expression or upload a molecule file. |
| eihealth.01100011 | 400 | Only finished model can be used, the status of model {0} created by {1} is {2}. | Check status of model. |
| eihealth.01100006 | 403 | You do not have permission to operate the model {0}, this model is created by {1}. | Check that you are the creator of the model {0}. |
| eihealth.01100008 | 403 | You are not the member of the project {0} and not allowed to use project data. | Use the data of the project of which the current user is a member. |
| eihealth.01100009 | 403 | Custom models are only supported in the profession mode. | Please upgrade to the profession mode. |
| eihealth.01100012 | 404 | The drug model {0} not exist. | Check whether the drug model exist. |
| eihealth.01100005 | 409 | You have created a drug model with the same name. | Change the drug model name |
| eihealth.03000001 | 400 | invalid request data. | Check the request body based on the information provided in the error details. |
| eihealth.03001002 | 400 | invalid task data. | Check the task data based on the information provided in the error details. |
| eihealth.03011001 | 400 | Text type error. | Change the input text to a string type. |
| eihealth.03011002 | 400 | Input key error. | Change the keyword to "text". |
| eihealth.03011003 | 400 | Text length error. | The length of the input text must range from 1 to 256 characters. |
| eihealth.01000002 | 401 | Authentication failed. | Check whether the user name and password are correct. |
| eihealth.01000017 | 401 | Invalid Referer. | Invalid Referer. Check the browser settings. |
| eihealth.01070004 | 401 | The username or password is incorrect. You will be locked out for {1} minutes after {0} more failed attempts. | Please verify that the user name and password are correct

 |
| eihealth.01070005 | 401 | Your account has been locked. Try again in {0} minutes. | Please try again later

 |
| eihealth.03000002 | 401 | invalid project id. | Check that the project ID provided in the URL is correct |
| eihealth.03000003 | 401 | invalid token. | Check whether X-Auth-Token in the request header is correct. |
| eihealth.03001003 | 401 | unauthorized task. | Check whether the task ID is correct. |
| eihealth.03011004 | 401 | Authentication error. | Check whether the entered token is correct. |
| eihealth.01000003 | 403 | The token has expired. | The token has expired. Please refresh it. |
| eihealth.01000019 | 403 | Forbidden access | Forbidden access. |
| eihealth.01000052 | 403 | The number of directories and files that are prohibited from being deleted has exceeded the limit of {0}. | Please check if the number of directories and files prohibited from deletion exceeds the limit. |
| eihealth.01000055 | 403 | The data storage is full, please contact the project administrator to configure the storage quota of the project. | The data storage is full, please contact the project administrator to configure the storage quota of the project. |
| eihealth.01000056 | 403 | The upper directory {0} has been configured to deny deletion, the {1} cannot be operated. | Please check whether the upper directory is configured to deny deletion. |
| eihealth.01000058 | 403 | This asset version is not published and cannot be subscribed. | Please choose asset which is published in asset market. |
| eihealth.01000064 | 403 | Autoscaler plugin is not available. Service is forbidden. | Please contact administrator. |
| eihealth.01010042 | 403 | You do not have the permission to get this user's detail |  |
| eihealth.01010061 | 403 | Not agree privacy statement. | Please agree privacy statement |
| eihealth.01030003 | 403 | You are not authorized to perform this operation. | Please contact the owner user to turn on / off the {share / download / delete / encrypt} permission of the project. |
| eihealth.01030029 | 403 | Does not support quote cold type bucket. | Does not support quote cold type bucket, please chose another type bucket. |
| eihealth.01030030 | 403 | The operation of cold type data is not supported. | Please select other type file. |
| eihealth.01030034 | 403 | Current folder is the parent folder of quoted data. No permission to archive it. | Check the folder you choose is quoted. |
| eihealth.01030035 | 403 | This region is not supported. Select a bucket in another region. | This region is not supported. Select a bucket in another region. |
| eihealth.01030037 | 403 | Bucket encryption is not support for now. | Do not set bucket encryption. |
| eihealth.01050017 | 403 | You can't publish asset that use imported or subscribed image. |  |
| eihealth.01050118 | 403 | You can't publish imported or subscribed assets. |  |
| eihealth.01050507 | 403 | You are not authorized to perform this operation, Please contact the owner user to open the share permission of the project. |  |
| eihealth.01080007 | 403 | Do not have permissions to operate this asset version.  | Only platform administrator or publisher has rights to operate.  |
| eihealth.01080009 | 403 | Current asset cannot be accessed because it does not have published version. | Please choose published asset. |
| eihealth.01090020 | 403 | Cannot create job because nextflow engine is not installed. | Please install nextflow engine. |
| eihealth.03000004 | 403 | api call exceeds the limit number. | Contact O&M personnel. |
| eihealth.01000001 | 404 | Request url not found. | Check whether the request url is right. |
| eihealth.01000006 | 404 | Project is not available. | Checking the project status. |
| eihealth.01000011 | 404 | The object {0} does not exist. | Check whether the object is exist. |
| eihealth.01000012 | 404 | Asset with id: {0} version: {1} does not exist. | Check asset id and version |
| eihealth.01010032 | 404 | The user does not exist in the system. |  |
| eihealth.01010036 | 404 | The user does not exist in IAM. |  |
| eihealth.01020002 | 404 | User {0} does not have project with ID {1}. | Please check whether the project ID is correct. |
| eihealth.01020004 | 404 | The image does not exist. | Please check whether the image ID is correct |
| eihealth.01020005 | 404 | The image tag does not exist. | Please check whether the tag  is correct. |
| eihealth.01020014 | 404 | The user is not a project member. | Please check whether the user ID is correct. |
| eihealth.01020020 | 404 | Version {0} of the image with the ID {1} cannot be found. | Please check whether the asset ID and version are correct. |
| eihealth.01020022 | 404 | The remote image repository {0} does not exist. | Please use the client to upload the image. |
| eihealth.01020023 | 404 | The tag {0} does not exist in the remote image repository {1}. | Please use the client to upload the image. |
| eihealth.01020038 | 404 | The data object does not exist. | Check that the path to the target object is correct. |
| eihealth.01030001 | 404 | The data object does not exist. | Check that the path to the target object is correct. |
| eihealth.01030020 | 404 | Query folder does not exist. | The query directory does not exist. |
| eihealth.01030027 | 404 | The data job does not exist. | Check that the data job id is correct. |
| eihealth.01030028 | 404 | Version {0} of the data with the ID {1} cannot be found. | Please check whether the asset ID and version are correct. |
| eihealth.01030036 | 404 | The quoted bucket does not exist. | Quoted bucket does not exist, please delete this quote. |
| eihealth.01030041 | 404 | Data has been deleted from OBS or OBSFS. | Check whether the original data exists. |
| eihealth.01040006 | 404 | The template does not exist. |  |
| eihealth.01040013 | 404 | Source template {0} does not exist in the source project. |  |
| eihealth.01040019 | 404 | Source database {0} does not exist. |  |
| eihealth.01050001 | 404 | The image {0} does not exist. |  |
| eihealth.01050002 | 404 | The subscribed asset does not exist. |  |
| eihealth.01050003 | 404 | The app {0} does not exist in project. |  |
| eihealth.01050102 | 404 | The workflow {0} does not exist in project. |  |
| eihealth.01050202 | 404 | The job {0} does not exist in the project. |  |
| eihealth.01050204 | 404 | The task {0} does not exist in the job {1}. |  |
| eihealth.01050222 | 404 | The task instance {0} does not exist in the task {1}. |  |
| eihealth.01050304 | 404 | The column {0} does not exist in database. |  |
| eihealth.01050307 | 404 | The autojob {0} does not exist in project. |  |
| eihealth.01050313 | 404 | The column name {0} does not exist in database. |  |
| eihealth.01060003 | 404 | The notebook does not exist. |  |
| eihealth.01080002 | 404 | The asset does not exist | Check if asset_id is exist. |
| eihealth.01080003 | 404 | This version does not exist | Check if this version is exist. |
| eihealth.03001001 | 404 | invalid task id. | Check whether the task ID is correct. |
| eihealth.03011005 | 404 | Not found the page. | Check whether the entered URL is correct. |
| eihealth.01000062 | 408 | Resource creation timed out. | Contact HUAWEI CLOUD technical support. |
| eihealth.01000022 | 409 | Resource conflict detected. |  |
| eihealth.01000033 | 409 | The quantity of {0} exceeds the quota limit. |  |
| eihealth.01000044 | 409 | {0} already exists. | Check whether the object exists. |
| eihealth.01000059 | 409 | Asset with same name and version already exists. | Please change asset name or version. |
| eihealth.01010059 | 409 | The tag name {0} already exists. |  |
| eihealth.01010066 | 409 | Platform already has this user. Cannot import again. | Please choose another user to import. |
| eihealth.01020019 | 409 | Image {0} : {1} has already been subscribed. | Please check whether the version of the image asset to be subscribed is correct. |
| eihealth.01020032 | 409 | LabelPage {0} already exists. | Please use other name to create labelPage. |
| eihealth.01020045 | 409 | Asset {0}:{1} has been published again. Please delete the old one in your project and subscribe it again. | Please delete the old image in your project and subscribe it again. |
| eihealth.01050004 | 409 | An app with the same name ({0}) and version ({1}) already exists. |  |
| eihealth.01050103 | 409 | A workflow with the same name ({0}) and version ({1}) already exists. |  |
| eihealth.01050113 | 409 | The workflow {0} has been imported and is currently called {1}. |  |
| eihealth.01080006 | 409 | Asset with same asset_name and version already exists in internal assets.  | Please change asset_name or version. |
| eihealth.01000099 | 423 | The medical platform cannot use storage resources because your account is in arrears. Please recharge your account as soon as possible. | The medical platform cannot use storage resources because your account is in arrears. Please recharge your account as soon as possible. |
| eihealth.01010062 | 423 | Request verification code too frequently. Please try later. | Please try later. |
| eihealth.01000036 | 429 | Too many requests. Please try later. |  |
| eihealth.01000065 | 429 | Autoscaler plugin is upgrading. Please try later. | Autoscaler plugin is upgrading. Please try later. |
| eihealth.01020035 | 429 | The system is busy. Please try again later. | The system is busy. Please try again later. |
| eihealth.01030031 | 429 | The system is busy. Please try again later. | The system is busy. Please try again later. |
| eihealth.01000004 | 500 | Internal error. | Internal error. |
| eihealth.01000005 | 500 | Service {0} status unknown. | Check whether the specified service is normal. |
| eihealth.01000021 | 500 | System is busy, please try later; |  |
| eihealth.01000023 | 500 | Version upgrade failed. |  |
| eihealth.01000024 | 500 | Requests too frequent. |  |
| eihealth.01000034 | 500 | Quota of internal service resource is used out. |  |
| eihealth.01000037 | 500 | System is busy. Please try later. |  |
| eihealth.01000047 | 500 | This spec is sold out. | Please choose another spec or contact the administrator. |
| eihealth.01020039 | 500 | Create project failed. | Please contact technical support. |
| eihealth.01040037 | 500 | Database service is not available now. Please check the database resource is created successfully | Please check the database resource is created successfully |
| eihealth.03009999 | 500 | internal error. | Contact O&M personnel. |
| eihealth.03010031 | 500 | Algorithm service error. | Contact the O&M personnel. |
| eihealth.01000038 | 503 | Service Unavailable |  |
| eihealth.01000048 | 503 | Service is unavailable now. Please check the resource is created successfully. | Please check the resource is created successfully. |
| eihealth.01070006 | 503 | IAM service error, please try later. | IAM service error, please try later. |
| eihealth.01100035 | 400 | Ion type can not be None when charge is balanced. | Please check balanced_charge and ion_type. |
| eihealth.01100013 | 400 | Only support molecular optimization, molecular docking, target pocket molecules, or ADMET prediction tasks. | Please select molecular optimization, molecular docking, target pocket molecules, or ADMET prediction tasks. |
| eihealth.01100014 | 400 | The drug job not completed. | Waiting for the drug job to be completed. |
| eihealth.01100036 | 400 | There are models that are not built from the base model: {0}. | Choose models that are built from the base model. |
| eihealth.01100037 | 403 | Feature {0} is not supported on this platform. | Please upgrade professional platform. |
| eihealth.01100016 | 409 | This CSS cluster has been bound, the name of bound CSS cluster is {0}. | Please choose other CSS cluster. |
| eihealth.01100038 | 400 | The base_model_id should not be blank. | Please check base_model_id. |
| eihealth.01100039 | 400 | Interactions cannot be added when no bind sites. | Please check constraints. |
| eihealth.01100017 | 400 | Failed to connect CSS cluster. | Please check admin name, admin password or public ip. |
| eihealth.01100018 | 400 | CSS cluster named {0} has been deleted, please rebind the CSS cluster. | Please rebind the CSS cluster. |
| eihealth.01100019 | 403 | You do not have permission to operate the database {0}, this database is created by {1}. | Check that you are the creator of the database {0}. |
| eihealth.01020052 | 400 | The bucket is already used by other project. | Please select other bucket. |
| eihealth.01020051 | 400 | The bucket selected is not a parallel file system. | Please select a parallel file system. |
| eihealth.01020050 | 404 | The bucket {0} does not exist. | Please select an existing bucket. |
| eihealth.01100030 | 400 | Failed to create custom database, detail message: {0}. | Please check the status of the used CSS cluster or the contents of the file for creating the database. |
| eihealth.01100031 | 400 | Failed to delete custom database, detail message: {0}. | Please check the status of the used CSS cluster. |
| eihealth.01100032 | 400 | Download failed, detail message: {0}. | Please check result file of job. |
| eihealth.01100033 | 400 | Database {0} is not supported. | Please check database. |
| eihealth.01100034 | 400 | The database {0} can not support generation job. | Please choose database again. |
| eihealth.01010072 | 409 | Intern user conflicts. Please contact the service. | Please create service tickets to contact the service. |
| eihealth.01030044 | 400 | The specified starting position for downloading cannot be greater than the ending position, and it cannot exceed the size of the object. | Please check starting position and end position. |
| eihealth.01030042 | 400 | Data could not be downloaded from this URL. | Please check the URL of the data download. |
| eihealth.01030043 | 400 | Retries are not supported due to version upgrade. | Please create another job. |
| eihealth.01100024 | 400 | The column {0} doesn't exist in csv data file. | Please check if the column names exist in csv data file. |
| eihealth.01020049 | 409 | There exist the same bucket name in this account. | Please enter a new bucket name or delete the existing bucket. |
| eihealth.01100025 | 403 | Custom databases are only supported in the profession mode. | Please upgrade to the profession mode. |
| eihealth.01020048 | 400 | The list parameter  out lower bound. | Please check the number of elements in the list parameter. |
| eihealth.01100026 | 400 | The type of job must be one of DOCKING, OPTIMIZATION, POC_MOL_DESIGN and GENERATION. | Please check type of job. |
| eihealth.01020047 | 400 | The role is not supported in current platform. | Please choose other roles. |
| eihealth.01100027 | 400 | The job_result_url must belong to job. | Please check url of job result. |
| eihealth.01100028 | 400 | Chinese characters is not allowed in columns. | Please check if the column names contain Chinese characters. |
| eihealth.01100029 | 400 | Columns in file cannot be duplicated. | Please check the columns in file. |
| eihealth.01100040 | 400 | Duplicated interactions are not allowed: {0}__{1}. | Please check interactions. |
| eihealth.01100041 | 400 | Duplicated receptors are not supported: {0}. | Please check duplicated receptors. |
| eihealth.01100020 | 400 | Only finished database can be set up for sharing or appending data. | Check status of database. |
| eihealth.01100021 | 409 | A database with the same name has already been created by {0}. | Please change the database name. |
| eihealth.01100022 | 400 | Official database is not allowed to operate. | Official database is not allowed to operate. |
| eihealth.01100023 | 400 | The column must include SMILES and NAME. | Please check if the column names include SMILES and NAME. |
| eihealth.01050318 | 400 | The referenced database can not be used to submit autojobs. |  |
| eihealth.01000069 | 403 | The OBS file path {0} is not permitted to access. | Check that you have permission to access the file path. |
| eihealth.01000068 | 403 | This api is not supported on current platform. | Please check if this api is supported. |
| eihealth.01000067 | 429 | Too many requests. Please try later. | Too many requests. Please try later. |
| eihealth.01050228 | 400 | Number of running job has exceeded limit. |  |
| eihealth.01090022 | 400 | The data in external OBS buckets are not supported as nextflowparameters. |  |

