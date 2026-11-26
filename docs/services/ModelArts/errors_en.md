# ModelArts (ModelArts) Error Codes

This file is the model error code table for all operations of the service ModelArts. The "Common Error Codes" section of each operation document references this file.

| Error Code | HTTP Status | Description | Solution |
| --- | --- | --- | --- |
| ModelArts.0116 | 100 | The expected {0} exceeds the quota limit. | Contact the administrator to increase the quota. |
| ModelArts.6768 | 100 | SSH configuration is missing, target image {0} only support SSH dev service. | Select a proper image. |
| ModelArts.4606 | 200 | The sample has been reviewed. | Proceed with follow-up operations. |
| ModelArts.4900 | 200 | The training job has been prepared. | Proceed with follow-up operations. |
| ModelArts.4902 | 200 | Labels are being exported. | Wait until labels are exported. |
| ModelArts.4904 | 200 | Labels have been exported. | Proceed with follow-up operations. |
| ModelArts.4910 | 200 | The model import task has been submitted. | Proceed with follow-up operations. |
| ModelArts.4912 | 200 | The model import task has been executed. | Proceed with follow-up operations. |
| ModelArts.4914 | 200 | The auto labeling task has been submitted. | Wait until the task is complete. |
| ModelArts.4916 | 200 | The auto labeling task has been executed. | Proceed with follow-up operations. |
| ModelArts.4918 | 200 | The import task has been submitted. | Wait until the task is complete. |
| ModelArts.4920 | 200 | The import task has been executed. | Proceed with follow-up operations. |
| ModelArts.4926 | 200 | Collecting hard examples has been submitted. | Wait until the task is complete. |
| ModelArts.4950 | 200 | The auto inference task has been submitted. | Wait until the task is complete. |
| ModelArts.4952 | 200 | The auto inference task has been executed. | Proceed with follow-up operations. |
| ModelArts.4960 | 200 | The auto grouping task has been submitted. | Wait until the task is complete. |
| ModelArts.4962 | 200 | The auto grouping task has been executed. | Proceed with follow-up operations. |
| ModelArts.4964 | 200 | The auto grouping task is already running. | Please wait. |
| ModelArts.2776 | 204 | not ready for fetch log, wait for training to return data | Please try again later. |
| ModelArts.2777 | 204 | not ready for fetch metric, wait for training to return data | Please try again later. |
| ModelArts.0101 | 400 | Invalid parameter. | Enter the correct parameter as prompted. |
| ModelArts.0102 | 400 | The workspace does not exist. | Check the current workspace. |
| ModelArts.0104 | 400 | Parameter error. | Check the parameter settings. |
| ModelArts.0107 | 400 | Invalid parameter values ({0}, {1}). | Check whether the parameter values are valid. |
| ModelArts.0113 | 400 | Failed to create the notebook instance due to the exhausted quota. | Contact the administrator for a higher quota. |
| ModelArts.0118 | 400 | The expected %s exceeds the quota limit. | Release idle resources, or apply for more quotas |
| ModelArts.0204 | 400 | No project ID included in the token. | Ensure that the project token is used. |
| ModelArts.0210 | 400 | The project ID is invalid. | Check the project ID. |
| ModelArts.0420 | 400 | Failed to query agency. | System error. Contact technical support. |
| ModelArts.0421 | 400 | Failed to create agency. | System error. Contact technical support. |
| ModelArts.0422 | 400 | Failed to query users. | System error. Contact technical support. |
| ModelArts.0423 | 400 | Disagree with service statement. | System error. Contact technical support. |
| ModelArts.0424 | 400 | User authorization information already exists. | Authorization already exists. To update the authorization, delete the original one and add new authorization. |
| ModelArts.0425 | 400 | Failed to add user authorization information. | System error. Contact technical support. |
| ModelArts.0426 | 400 | Failed to delete user authorization information. | System error. Contact technical support. |
| ModelArts.0427 | 400 | Failed to get user authorization information. | System error. Contact technical support. |
| ModelArts.0428 | 400 | Failed to update agency. | System error. Contact technical support. |
| ModelArts.0429 | 400 | The authorization does not exist. Check whether the user_id is correct. | Check whether the user_id is correct. |
| ModelArts.0430 | 400 | Failed to query agency grants. | System error. Contact technical support. |
| ModelArts.0431 | 400 | Failed to query agency quotas. | System error. Contact technical support. |
| ModelArts.1002 | 400 | OBS operation failed. | Ensure that the OBS service is available. |
| ModelArts.1003 | 400 | The user account is abnormal (expired or frozen) or the user does not have the permission to perform the OBS operation. | For details, see What Do I Do If a Message Indicating Insufficient Permissions Is Displayed When I Use ModelArts? |
| ModelArts.1120 | 400 | Parameter verification failed. | System error. Contact technical support. |
| ModelArts.2750 | 400 | Duplicate evaluation job (name %s). | Change evaluation job name. |
| ModelArts.2751 | 400 | Duplicate training job (name %s). | Change training job name. |
| ModelArts.2752 | 400 | An algorithm with the same name and version already exists. | Check the validity of the algorithm information in the request. |
| ModelArts.2753 | 400 | input and output channel information is not standardized. | Check the validity of the input and output channel information in the request. |
| ModelArts.2754 | 400 | Only one output channel can be configured as ModelArts hosted output. | Check the validity of the output path information in the request. |
| ModelArts.2755 | 400 | algorithm not found. | Check whether the training project information in the request is valid. |
| ModelArts.2756 | 400 | Duplicate name with subscribed algorithm. | Check whether the training project information in the request is valid. |
| ModelArts.2757 | 400 | code directory path error. | Check whether the training project information in the request is valid. |
| ModelArts.2758 | 400 | code startup file path error. | Check whether the training project information in the request is valid. |
| ModelArts.2759 | 400 | Insufficient quota, too many code files, upport uploading up to %s files. | Please check the number of code files. |
| ModelArts.2760 | 400 | Insufficient quota, too many levels of code directories, supporting up to %s directories | Please check the code directory depth. |
| ModelArts.2761 | 400 | Insufficient quota, the code file takes up too much storage space, supporting up to %s GB | Please check the code directory depth. |
| ModelArts.2762 | 400 | Duplicate flavor code (%s). | Change flavor code message. |
| ModelArts.2763 | 400 | The selected flavor is invalid. | Check the validity of the flavor in the request. |
| ModelArts.2764 | 400 | Invalid query parameter (%s). | Check the validity of the parameter in the request. |
| ModelArts.2765 | 400 | character variables must be within the preset parameters. | Please enter the variable value based on the preset range. |
| ModelArts.2766 | 400 | Missing default value. | Please enter the default value. |
| ModelArts.2767 | 400 | parameter key repeat. | Please rename the parameter name. |
| ModelArts.2768 | 400 | Default value does not match parameter type. | Please check the default parameter type. |
| ModelArts.2769 | 400 | default value is not in the setting range. | Please ensure that the default value is within the range. |
| ModelArts.2770 | 400 | Parameter range error. | Please enter another value range. |
| ModelArts.2771 | 400 | No permission to modify. | Please check the user permission. |
| ModelArts.2772 | 400 | Current algorithm creation failed. To ensure the availability of the algorithm, please reselect the code directory and startup file. | Please reselect the code directory and startup file. |
| ModelArts.2773 | 400 | get obs object content error. | Please check the file permission. |
| ModelArts.2774 | 400 | parse parameter error. | Hyperparameters are parsed as beta. If the parsing result is improper, manually enter the value. |
| ModelArts.2775 | 400 | Training job (ID: %s) not found. | Check whether the training job information in the request is valid. |
| ModelArts.2778 | 400 | Model evaluation job (ID: %s) not found. | Check whether the job ID in the request is valid. |
| ModelArts.2779 | 400 | Model evaluation job version (ID: %s) not found. | Check whether the evaluation job version information in the request is valid. |
| ModelArts.2780 | 400 | AI engine(id:%s) not found. | Check whether the engine informer in the request is valid. |
| ModelArts.2781 | 400 | Flavor (%s) not found. | Check whether the flavor in the request is valid. |
| ModelArts.2782 | 400 | Dataset version (ID: %s) not found. | Check whether the dataset version ID in the request is valid. |
| ModelArts.2783 | 400 | Dataset (ID: %s) not found. | Check whether the dataset ID in the request is valid. |
| ModelArts.2787 | 400 | Invalid JSON request body. | Check the request body. |
| ModelArts.2788 | 400 | Invalid parameter(%s). | Check the request parameter. |
| ModelArts.2789 | 400 | Unsupported filtering item. | Check whether the filtering item is valid. |
| ModelArts.2790 | 400 | Unsupported sorting item. | Check whether the sorting item is valid. |
| ModelArts.2791 | 400 | Invalid obs path: %s, reason: %s. | Check the obs path. |
| ModelArts.2792 | 400 | The boot_file does not belong to the package_id directory. | Check whether boot_file and package_id are set correctly. |
| ModelArts.2793 | 400 | The number of flavor instances (%d) exceeds the maximum (%d). | Check the flavor. |
| ModelArts.2794 | 400 | Invalid model URL. | Check the model URL. |
| ModelArts.2795 | 400 | Failed to obtain the model: %s | Check whether the model is valid. |
| ModelArts.2797 | 400 | The evaluation results is not generated. | Wait for the evaluation results generated. |
| ModelArts.2798 | 400 | Unsupported model id:%s | Check whether the model id is valid. |
| ModelArts.2801 | 400 | federation ID (%s) not found. | Check whether the federation id is valid. |
| ModelArts.2802 | 400 | Invalid codeDir path: %s. | Check the codeDir path. |
| ModelArts.2804 | 400 | The current user does not have sufficient permission to authorize all sub-users of the tenant. | Please confirm user's iam permission |
| ModelArts.2805 | 400 | The participant to be invited contains the IAM user ID of the current account(%s). | Ensure that the user list does not contain the IAM user ID of the current account. |
| ModelArts.2806 | 400 | Custom image jobs command and engine.url cannot be empty. | Check whether the command and engine.url is valid. |
| ModelArts.2807 | 400 | Unsupported condition key (%s) | Check whether the key of search is valid. |
| ModelArts.2808 | 400 | Unsupported condition operator (%s) | Check whether the operator of search is valid. |
| ModelArts.2809 | 400 | Unsupported condition value (%s) | Check whether the value of search is valid. |
| ModelArts.2810 | 400 | Custom image query failure | Check whether the image_url is valid. |
| ModelArts.2811 | 400 | Custom image share-create failure | Check whether the image_url is valid. |
| ModelArts.2812 | 400 | Unsupported action type:%s | Check whether the action type is valid. |
| ModelArts.2814 | 400 | Job algorithm configuration(%s) does not match algorithm management configuration. | Please check the parameter is valid. |
| ModelArts.2815 | 400 | Exceed quota limit of resource(%s). | Please release the resources in use or apply for an expanded quota. |
| ModelArts.2816 | 400 | The parameter(%s) exceeds the upper limit %s. | Please enter another value range. |
| ModelArts.2817 | 400 | algorithm(%s) is not ready to share. | Please wait for the algorithm to complete creation. |
| ModelArts.2818 | 400 | the log file is not generated | Please view the log after the log is generated. |
| ModelArts.2819 | 400 | the log file has been cleared | Please select obs url to upload your logs when creating training jobs. |
| ModelArts.2820 | 400 | the log storage path cannot be found | please use old API to view the log |
| ModelArts.2821 | 400 | Duplicate algorithm (name %s). | The algorithm name already exists, Please change algorithm name. |
| ModelArts.2822 | 400 | The log export path is not set. | Please set the log export path. |
| ModelArts.2823 | 400 | Policy doesn't  allow to be performed. domain id %s, config domain id %s. | Please check domain id in configfile and Request Header. |
| ModelArts.2824 | 400 | The search indicators is duplicate. | Check whether the search indicators is duplicate. |
| ModelArts.2825 | 400 | The parameter (%s) value type error. | Ensure that the parameter value type is correct. |
| ModelArts.2826 | 400 | The search parameters error. | Please enter another search parameter. |
| ModelArts.2827 | 400 | Unable to perform failure analysis on jobs that did not fail. | Please perform a failure analysis on the failed training job. |
| ModelArts.2828 | 400 | Failed to get the reason for training job failure. | Unknown failure. Contact technical support. |
| ModelArts.2829 | 400 | Duplicate training engine (name %s). | Change training engine name. |
| ModelArts.2830 | 400 | Custom image jobs engine_id cannot be empty. | Check whether the engine_id is valid. |
| ModelArts.2831 | 400 | Failure to provide feedback on failure results. | Please give feedback on the failed job for which the reason has been analyzed. |
| ModelArts.2832 | 400 | The AI engine verison which you are using is too old, it has been removed. | Please use the latest version of AI engine. |
| ModelArts.2833 | 400 | The job quantity exceeds the maximum number (%d) of jobs that can be created by a single user of the free flavor. | Please delete other free flavor job. |
| ModelArts.2834 | 400 | Does not support data type (%s). | Change to a supported data type. |
| ModelArts.2835 | 400 | Get size of input channel time out. | Please get size of folder in local file system or obs service. |
| ModelArts.2837 | 400 | The account has been restricted or frozen. | Please check the account. |
| ModelArts.2838 | 400 | Policy doesn't allow (%s) to be performed | Check the configuration of the fine-grained policy in IAM |
| ModelArts.2839 | 400 | Invalid MindSpore advanced configuration (%s). | Check the validity of the information in the request. |
| ModelArts.2840 | 400 | Engine or resource policy specified cannot be supported on this flavor. | Please reselect flavor. |
| ModelArts.2841 | 400 | Duplicate training experiment (name: %s). | Change training experiment name. |
| ModelArts.2842 | 400 | Training job (id: %s) not found. | Check whether the training experiment information in the request is valid. |
| ModelArts.2843 | 400 | Query vpc endpoint failed for reason (%s). | vpcep request failed, Contact technical support. |
| ModelArts.2844 | 400 | Change vpc endpoint policy failed for reason (%s). | vpcep request failed, Contact technical support. |
| ModelArts.2845 | 400 | SWR image size exceeded (%dGB > %dGB). | Please modify your swr image. |
| ModelArts.2846 | 400 | The type of training job (%s) does not match the type of training experiment (%s). | Please select a training experiment that matches the training job type. |
| ModelArts.2847 | 400 | The edge node (%s) current status is %s, cannot perform federated training. | Please select an available edge node. |
| ModelArts.2848 | 400 | Please check whether the parameter edge_node_id(%s) is correct, error detail: %s. | Please select an available edge node. |
| ModelArts.2849 | 400 | Exceeded maximum federation participants limit. | Please select other federations with participants below the limit. |
| ModelArts.2850 | 400 | Duplicate federation activity (name %s). | The federation activity name already exists, please change it. |
| ModelArts.2851 | 400 | you have already joined this federation activity(id %s). | Please select a federation activity that you have not yet joined. |
| ModelArts.2853 | 400 | Prohibition of federation activity status transitions from %s to %s. | This operation is prohibited. |
| ModelArts.2854 | 400 | Unsupported input/output channel remote type. | Change to a supported channel remote type. |
| ModelArts.2855 | 400 | Prohibition of run_user < %d when the training job is not in the dedicated pool. | This operation is prohibited. |
| ModelArts.2856 | 400 | Unable to publish this algorithm to gallery, because image of the algorithm is not own to you. | Please use the algorithm that image is own to you. |
| ModelArts.2857 | 400 | The local_code_dir parameter verification failed for reason(%s) | Check the validity of the information in the request. |
| ModelArts.2858 | 400 | Current operation not supported, (%s). | Please refer to hints. |
| ModelArts.2859 | 400 | The working_dir parameter verification failed for reason(%s) | Check the validity of the information in the request. |
| ModelArts.2879 | 400 | Job runtime_type is not debug | Please adjust job runtime_type to debug |
| ModelArts.2880 | 400 | ImageSaveJob is exist | Please wait ImageSaveJob to be completed |
| ModelArts.2883 | 400 | training job secondary_phase is not running | Please check training job secondary_phase |
| ModelArts.2884 | 400 | image tag and image name is exist | Please check the image tag and name is unique in namespace |
| ModelArts.2885 | 400 | the access of user swr is exception | Please check the image namespace is exist or user authorization is enough |
| ModelArts.2886 | 400 | Pool (%s) is not a training pool | Please check whether the pool supports the training job type |
| ModelArts.2887 | 400 | Pool (%s) is not running | Please check the status of the pool |
| ModelArts.2889 | 400 | Get pool (%s) failed.%s | Please check the validity of the pool in the request |
| ModelArts.2891 | 400 | workspace access error,error message is %s, error code is %s | Please try to solve by error message |
| ModelArts.3015 | 400 | The model configuration file does not comply with file specifications. | Check whether config.json or initial_config complies with the specifications. |
| ModelArts.3016 | 400 | Failed to parse the configuration file because the field, type, or format is not supported. | Check whether the field is correct as prompted. |
| ModelArts.3017 | 400 | Failed to publish the model because the model source path does not meet specifications. | Check whether the source_location value complies with the specifications. |
| ModelArts.3023 | 400 | Invalid model label {0}. | Ensure that a model label starts with a letter or a Chinese character and contains a maximum of 64 characters, including letters, digits, underscores (_), and Chinese characters. |
| ModelArts.3024 | 400 | Incorrect configuration. Check whether the configuration complies with the template requirements. | The parameter configuration does not comply with the template requirements. Modify the configuration. |
| ModelArts.3025 | 400 | User {0} does not have permission to share data with all users. | Only the administrator or accounts in the whitelist have permission to share data with all users. |
| ModelArts.3026 | 400 | Failed to delete input/output mode {0} because it is being used by a template. | Find the template that is using the input/output mode, disassociate the mode from the template, and delete the mode again. |
| ModelArts.3027 | 400 | Input/Output mode {0} used by the template cannot be shared. | Select another mode. |
| ModelArts.3028 | 400 | Failed to publish the model. Select an input/output mode. | Select another input/output mode and publish the model again. |
| ModelArts.3029 | 400 | Failed to publish the model because the template ID is unavailable. | Enter the template ID. |
| ModelArts.3030 | 400 | Failed to publish the model because the built-in input/output mode of template {0} cannot be changed. | Do not change the input/output mode of a template when publishing the template model. |
| ModelArts.3031 | 400 | Failed to cancel the sharing because image {0} is not shared with other users. | Ensure that image {0} is not shared with other users. |
| ModelArts.3032 | 400 | Failed to share image {0} with the administrator {0}. Check the image permission. | Perform operations according to the error message. |
| ModelArts.3033 | 400 | Failed to publish the template model because its label is left blank. | Set the model label. |
| ModelArts.3034 | 400 | Failed to publish the template model because the template field is left blank. | Set template. |
| ModelArts.3035 | 400 | Failed to preview the configuration file. | Either source_location or preview_config must be specified. |
| ModelArts.3036 | 400 | Failed to check parameter {0} because it is left blank. | Set parameters according to the error message. |
| ModelArts.3037 | 400 | Invalid parameter {0}:{1}. | Modify passwords as prompted. |
| ModelArts.3038 | 400 | Failed to perform the operation because domain_id is left blank. | Set domain_id as prompted. |
| ModelArts.3039 | 400 | Failed to perform the operation because input_id is repetitive. | Ensure that the input_id value is unique. |
| ModelArts.3040 | 400 | Failed to perform the operation because restraint can only be EXACT. | Change the restraint value to EXACT. |
| ModelArts.3041 | 400 | Failed to perform the operation because restraint can only be EXACT, ATLEAST, or ATMOST. | Change the restraint value to EXACT, ATLEAST, or ATMOST. |
| ModelArts.3063 | 400 | Failed to cancel mode sharing because the template using the mode is being shared. | Perform operations according to the error message. |
| ModelArts.3070 | 400 | The model does not belong to user {0}. | The domain ID of the subscribed model is different from the entered domain ID. Contact the model subscription service and check whether the entered domain ID is correct. |
| ModelArts.3072 | 400 | You cannot subscribe to your own model. | Use another account to subscribe to the model. |
| ModelArts.3074 | 400 | Failed to delete the subscribed model. | Unsubscribe from the model and try again. |
| ModelArts.3076 | 400 | Failed to perform the operation because the model cannot be deployed as an edge service. | The install_type of the model does not support edge service. |
| ModelArts.3077 | 400 | Failed to perform the operation because the model has been subscribed. | The model_source of the model has been set to subscribe. |
| ModelArts.3078 | 400 | Failed to perform the operation because the model status is abnormal. | Check the model status. |
| ModelArts.3079 | 400 | Failed to unsubscribe from the model because a license has been configured for the model. | Delete the license and unsubscribe from the model. |
| ModelArts.3514 | 400 | The input_params parameter for the batch service model is left blank. | Set input_params. |
| ModelArts.3515 | 400 | Failed to deploy the service because model {ID} is not ready. | Try again after the model is ready. |
| ModelArts.3516 | 400 | Failed to deploy the service due to duplicate model versions. | Correct the model version list to ensure that no duplicate model versions exist. |
| ModelArts.3518 | 400 | Service {type} has not been enabled or authorized. | Enable or authorize the service. |
| ModelArts.3519 | 400 | Services in the deploying, running, stopping, or deleting state cannot be updated. | Do not update services in the deploying, running, stopping, or deleting state. |
| ModelArts.3520 | 400 | The total number of {type} services has reached the maximum allowed limit {quantity}. | Delete the services that are no longer used or contact service O&M personnel to increase the quantity quota. |
| ModelArts.3521 | 400 | The total number of {type} services in the running state has reached the maximum allowed limit {quantity}. | Delete the services that are no longer used or contact service O&M personnel to increase the quantity quota. |
| ModelArts.3522 | 400 | The total number of {type} service instances has reached the maximum allowed limit {quantity}. | Delete the service instances that are no longer used or contact service O&M personnel to increase the quantity quota. |
| ModelArts.3523 | 400 | Service {name} has been subscribed. | Directly use the subscribed service. |
| ModelArts.3524 | 400 | Failed to subscribe to the service because {Reason}. | Locate the fault based on the failure cause. |
| ModelArts.3525 | 400 | Failed to update service {name} because it is a shared service. | Do not update a shared service. |
| ModelArts.3527 | 400 | Failed to subscribe to service {ID} because it is a {type} service. | The service of this type cannot be subscribed to. |
| ModelArts.3528 | 400 | Failed to subscribe to service {ID} because it is your service. | You cannot subscribe to services published by yourself. |
| ModelArts.3529 | 400 | Model {ID} of service {ID} does not exist. | Ensure that the model ID is correctly set and that the model belongs to the target service. |
| ModelArts.3531 | 400 | A QR code has been created for service {ID}. | The QR code has been created for the service and does not need to be created again. |
| ModelArts.3532 | 400 | A QR code has not been created for service {ID}. | Create a QR code for the service and try again. |
| ModelArts.3533 | 400 | The selected edge node flavor does not support {GPU/NPU}. | Add the target hardware support to the selected edge node, or use another edge node that supports the target hardware. |
| ModelArts.3534 | 400 | The security group must contain at least one inbound rule to permit the requests whose protocol is TCP, source address is 0.0.0.0/0, and port number is 8080. | Add the inbound rule to the security group. |
| ModelArts.3535 | 400 | Subservice {name} of service {name} does not exist. | Ensure that the subservice name is correctly set and that the subservice belongs to the target service. |
| ModelArts.3536 | 400 | You have subscribed to subservice {name} of service {name}. | Directly use the subscribed subservice. |
| ModelArts.3538 | 400 | At most one requirement notification is allowed for service {name}. | Check the configuration and ensure that no more than one requirement notification is configured for service {name}. |
| ModelArts.3540 | 400 | You are not the owner of service {name}. | This operation can be performed only by the service owner. |
| ModelArts.3541 | 400 | Error code {error code} of service {name} does not exist. | Ensure that the error code is correctly set and that the error code belongs to the target service. |
| ModelArts.3542 | 400 | Error code {error code} of service {name} already exists. | Change the error code and try again. |
| ModelArts.3544 | 400 | Failed to parse the CNAME domain. | Check whether the URL is correct. |
| ModelArts.3545 | 400 | Invalid certificate or private key. | Check whether the certificate or private key is correctly configured. |
| ModelArts.3547 | 400 | Cluster {ID} does not exist. | Check whether the cluster ID is correct. |
| ModelArts.3548 | 400 | Path {path} is not a valid regular expression. | Check whether the path is correct. |
| ModelArts.3549 | 400 | Duplicate error code {error code} in the request body. | Modify the error code to ensure that the error code is unique. |
| ModelArts.3550 | 400 | Domain {noun} has been used. | Change the domain name and try again. |
| ModelArts.3551 | 400 | OBS path {path} does not exist. | Check whether the OBS path is correct. |
| ModelArts.3552 | 400 | The resource_id value is not in the range from 0 to 64. | Check whether RESOURCE_SPEC_CODE is too long. |
| ModelArts.3553 | 400 | Service {name} has not been subscribed to. | Subscribe to the service and try again. |
| ModelArts.3554 | 400 | Cluster name {name} has been used. | Change the cluster name and try again. |
| ModelArts.3556 | 400 | AI service {ID} cannot be shared. | AI services cannot be shared. |
| ModelArts.3559 | 400 | Source error code {error code} of service {name} already exists. | Change the source error code and try again. |
| ModelArts.3560 | 400 | Subservice {ID} has not been subscribed for project {ID}. | Subscribe to the subservice and try again. |
| ModelArts.3561 | 400 | Insufficient node quota. | Contact service O&M personnel to increase the quota or delete unnecessary nodes to release resources. |
| ModelArts.3562 | 400 | The due_time value must be later than the current time. | Set the due_time parameter to a time later than the current time. |
| ModelArts.3564 | 400 | Sample collection for service {ID} has been created. | Do not create the task again. |
| ModelArts.3565 | 400 | Sample collection for service {ID} has not been created. | Create a service sample collection task and try again. |
| ModelArts.3566 | 400 | The default workspace cannot be modified. | Do not modify the default workspace. |
| ModelArts.3567 | 400 | OBS error because {cause}. | Locate the fault based on the failure cause. |
| ModelArts.3568 | 400 | The OBS client is abnormal. | Contact service O&M personnel. |
| ModelArts.3572 | 400 | Invalid OBS path {path}. | Check whether the OBS path is correct. |
| ModelArts.3573 | 400 | Failed to obtain the bucket name from OBS path {path}. | Check whether the OBS path is correct. |
| ModelArts.3574 | 400 | Failed to check OBS path {path}. | Check whether the OBS path is correct. |
| ModelArts.3576 | 400 | Failed to obtain the model quota. | Contact service O&M personnel. |
| ModelArts.3577 | 400 | Failed to update the model quota. | Contact service O&M personnel. |
| ModelArts.3578 | 400 | Insufficient model quota. | Increase the quota or delete the models that are no longer used, and try again. |
| ModelArts.3580 | 400 | The model has not been purchased. | Purchase the model and try again. |
| ModelArts.3582 | 400 | Failed to create edge configurations. | Contact service O&M personnel. |
| ModelArts.3583 | 400 | Failed to create the edge application due to an IEF platform error. | Contact service O&M personnel. |
| ModelArts.3584 | 400 | Failed to update the edge application. | Contact service O&M personnel. |
| ModelArts.3585 | 400 | The host port has been used by another edge application. | Use another port or contact service O&M personnel. |
| ModelArts.3586 | 400 | Failed to create the edge application. | Contact service O&M personnel. |
| ModelArts.3587 | 400 | Failed to delete the edge application. | Contact service O&M personnel. |
| ModelArts.3588 | 400 | Failed to create edge volumes and environments. | Contact service O&M personnel. |
| ModelArts.3589 | 400 | Model {ID} cannot be used to deploy the {type} service. | Select another deployment type. |
| ModelArts.3590 | 400 | Invalid expression rule. | Ensure that the rule complies with the Spring expression language syntax, and the expected result is of Boolean type. |
| ModelArts.3591 | 400 | Duplicate rules in extend-configs. | Modify the expression specifications to prevent duplicate expressions. |
| ModelArts.3592 | 400 | Incorrect model health check parameters. | Check whether the health check parameters of the model are correct. |
| ModelArts.3593 | 400 | The model has expired. | Purchase or subscribe to the model again. |
| ModelArts.3594 | 400 | Failed to obtain the edge instance. | Contact service O&M personnel. |
| ModelArts.3595 | 400 | Failed to create the application mesh. | Contact service O&M personnel. |
| ModelArts.3596 | 400 | Failed to update the application mesh. | Contact service O&M personnel. |
| ModelArts.3597 | 400 | Failed to use the service because the development environment has not been authorized to store and use your AK and SK. | Authorize the development environment to store and use your AK and SK. |
| ModelArts.3598 | 400 | Only running nodes can be selected. | Select a running node and try again. |
| ModelArts.3610 | 400 | Parameter {name} cannot be left blank. | Set the parameter and try again. |
| ModelArts.3611 | 400 | Failed to obtain batch processing task logs. | Contact service O&M personnel. |
| ModelArts.3612 | 400 | Failed to {create/update} service workload. The error code is {error code}. Try again later or submit a service ticket. | Try again or contact service O&M personnel. |
| ModelArts.3613 | 400 | Failed to register the service API. Try again later or submit a service ticket. | Try again or contact service O&M personnel. |
| ModelArts.3620 | 400 | Failed to obtain the number of associated services. | Contact service O&M personnel. |
| ModelArts.3811 | 400 | Failed to obtain the agency because {Reason}. | Locate the fault based on the failure cause. |
| ModelArts.3812 | 400 | Failed to create resource flavor code {code} because {Reason}. | Locate the fault based on the failure cause. |
| ModelArts.3813 | 400 | Failed to update resource flavor code {code} because {Reason}. | Locate the fault based on the failure cause. |
| ModelArts.3814 | 400 | Failed to delete resource flavor code {code} because {Reason}. | Locate the fault based on the failure cause. |
| ModelArts.3815 | 400 | Failed to delete subservice {ID} because {Reason}. | Locate the fault based on the failure cause. |
| ModelArts.3816 | 400 | Failed to create the proxy mapping because {reason}. | Locate the fault based on the failure cause. |
| ModelArts.3817 | 400 | Failed to update the proxy mapping path because {reason}. | Locate the fault based on the failure cause. |
| ModelArts.3818 | 400 | The agency of service {name} has been configured. | Do not repeat the operation. |
| ModelArts.3822 | 400 | The batch service does not exist. | Enter the correct batch service ID. |
| ModelArts.3825 | 400 | Failed to generate CDR data because {Reason}. | Locate the fault based on the failure cause. |
| ModelArts.3826 | 400 | Failed to create the API because {Reason}. | Locate the fault based on the failure cause. |
| ModelArts.3827 | 400 | Failed to subscribe to the API because {Reason}. | Locate the fault based on the failure cause. |
| ModelArts.3828 | 400 | Failed to unsubscribe from the API because {Reason}. | Locate the fault based on the failure cause. |
| ModelArts.3829 | 400 | Failed to update the API subscription because {Reason}. | Locate the fault based on the failure cause. |
| ModelArts.3830 | 400 | You are not allowed to change the billing mode from postpaid to prepaid. | Change the billing mode in CBC. |
| ModelArts.3831 | 400 | You are not allowed to change the billing mode from prepaid to postpaid. | Change the billing mode in CBC. |
| ModelArts.3832 | 400 | Failed to perform the operation because the subscription configuration has not modified. | Change the subscription configuration and try again. |
| ModelArts.3833 | 400 | Failed to delete the API because {Reason}. | Locate the fault based on the failure cause. |
| ModelArts.3834 | 400 | Failed to update the CBC metadata because {Reason}. | Locate the fault based on the failure cause. |
| ModelArts.3835 | 400 | Resource flavor code {code} of service {name} does not exist. | Ensure that the resource flavor code is correctly set and that the code belongs to the target service. |
| ModelArts.3836 | 400 | Resource flavor code {code} of project {1} does not exist. | Ensure that the resource flavor code is correctly set and that the code belongs to the target project. |
| ModelArts.3837 | 400 | Resource {ID} of project {1} does not exist. | Ensure that the resource ID is correctly set and that the resource belongs to the target project. |
| ModelArts.3838 | 400 | Hard example filtering of service {0} has not been enabled. | Enable hard example filtering for the service and try again. |
| ModelArts.3839 | 400 | Hard example filtering of service {0} has been enabled. | You do not need to enable it again. |
| ModelArts.3840 | 400 | Service {0} has more than one labeling type. | Modify the configuration to ensure that there is only one labeling type. |
| ModelArts.3841 | 400 | The labeling type is not object detection or image classification. | Change the labeling type to object detection or image classification. |
| ModelArts.3842 | 400 | The labeling type of service algorithm {0} does not match that of label task {1}. | Modify the labeling type or contact service O&M personnel. |
| ModelArts.3843 | 400 | Failed to obtain database {0}. | Contact service O&M personnel. |
| ModelArts.3844 | 400 | Failed to import the sample to dataset {0}. | Contact service O&M personnel. |
| ModelArts.3845 | 400 | No sample is available to be imported to OBS path {path} of service {ID}. | Try again or contact service O&M personnel. |
| ModelArts.3846 | 400 | Failed to add the lifecycle rule for the OBS bucket of service {ID}. | Contact service O&M personnel. |
| ModelArts.3847 | 400 | Failed to delete the lifecycle rule for the OBS bucket of service {ID}. | Contact service O&M personnel. |
| ModelArts.3848 | 400 | The service {ID} of the {import type} dataset already exists. | Check the request and select the correct service ID. |
| ModelArts.3849 | 400 | The service {ID} of the {import type} dataset does not exist. | Check whether the service ID is correct. |
| ModelArts.3850 | 400 | Hard example task {ID} of service {ID} does not exist. | Ensure that the hard example task ID is correctly set and that the task belongs to the target service. |
| ModelArts.3851 | 400 | The status {status value} of the hard example task {name} cannot be updated to {status value}. | Try again or contact service O&M personnel. |
| ModelArts.3852 | 400 | Failed to start hard example task {ID} because key OBS files have been deleted. | Try again or contact service O&M personnel. |
| ModelArts.3853 | 400 | The quota for selecting hard samples for project {ID} does not exist. | Create the quota and try again. |
| ModelArts.3854 | 400 | The quota for selecting hard samples for project {ID} already exists. | You do not need to create it again. |
| ModelArts.3856 | 400 | The number of free services has reached the maximum allowed limit {Number}. | Delete unnecessary free services to release resources. |
| ModelArts.3857 | 400 | The number of free services has reached the maximum allowed limit {Number}. | Delete unnecessary free services to release resources. |
| ModelArts.3862 | 400 | The URL {URL} has been added to the whitelist of the sub-service {ID}. | Do not repeat the operation. |
| ModelArts.3863 | 400 | The whitelist URL {ID} of the service {name} does not exist. | Ensure that the URL ID in the whitelist is correct and that the URL belongs to the corresponding service. |
| ModelArts.3864 | 400 | The sub-service {ID} of service {name} does not exist. | Ensure that the sub-service ID is correct and that the sub-service belongs to the corresponding service. |
| ModelArts.3865 | 400 | The number of the whitelist records downloaded by service {name} exceeds the upper limit {value}. | Contact service O&M personnel. |
| ModelArts.3866 | 400 | The domain ID {ID} and user ID {ID} already exist. | Do not repeat the operation. |
| ModelArts.3867 | 400 | The domain ID {ID} does not exist. | Check the request and enter the correct domain ID. |
| ModelArts.3868 | 400 | The domain ID {ID} and user ID {ID} do not exist. | Check the request and enter the correct domain ID and user ID. |
| ModelArts.3869 | 400 | Failed to delete the task type. Fault cause: {fault cause}. | Locate the fault based on the failure cause. |
| ModelArts.3870 | 400 | Failed to subscribe to the API. Fault cause: {fault cause}. | Contact service O&M personnel. |
| ModelArts.3871 | 400 | You are not allowed to subscribe to postpaid QPS for the task type. | Check the request parameter or contact service O&M personnel. |
| ModelArts.3872 | 400 | You are not allowed to change the billing mode of the task type from prepaid mode to postpaid QPS mode. | Check the request parameter or contact service O&M personnel. |
| ModelArts.3873 | 400 | The cluster {0} does not have the corresponding sub-service. | Check the request parameter or contact service O&M personnel. |
| ModelArts.3880 | 400 | Failed to create the AS policy. Fault cause: {fault cause}. | Locate the fault based on the failure cause. |
| ModelArts.3890 | 400 | The number of AS policies exceeds the upper limit {0}. | Delete unnecessary AS policies. |
| ModelArts.3892 | 400 | Failed to call the API due to the invalid CBC request. | Try again or contact service O&M personnel. |
| ModelArts.3894 | 400 | The specification configurations of the running environment {0} does not exist. | Set the flavor configurations for the running environment and try again. |
| ModelArts.3895 | 400 | The specification configurations of the running environment {0} already exist. | Do not repeat the operation. |
| ModelArts.3896 | 400 | The records of the resource specification code {0} in project {1} already exist. | Do not repeat the operation. |
| ModelArts.3897 | 400 | Failed to request {create/obtain/delete} the AS. Error code: {0}. | Try again or contact service O&M personnel. |
| ModelArts.3950 | 400 | Failed to obtain the AI service list. | Contact service O&M personnel. |
| ModelArts.3951 | 400 | Failed to parse the file {name}. | Ensure that the file name is correct. |
| ModelArts.3952 | 400 | Insufficient resources. | Try again later or contact service O&M personnel. |
| ModelArts.3953 | 400 | Failed to delete real-time service {ID} because it has been associated with AI service {name}. | Cancel the association between the real-time service and all AI services and try again. |
| ModelArts.3954 | 400 | The cloud resource specification {ID} does not exist. | Ensure that the cloud resource specification ID is correct. |
| ModelArts.3955 | 400 | The ID components in the cloud resource specification {ID} cannot be left blank. | Set the resource_id_components parameter and try again. |
| ModelArts.3976 | 400 | No resources are available for the selected specification. | Increase the number of nodes in the resource pool or purchase a resource pool of the required specifications. |
| ModelArts.4105 | 400 | The JSON format of the request body is incorrect. | Use a request body in correct JSON format. |
| ModelArts.4106 | 400 | Your account has been suspended. | Ensure your account balance is sufficient. |
| ModelArts.4111 | 400 | Invalid Region header. | Ensure the region header is correct. |
| ModelArts.4122 | 400 | The username or password is incorrect. | Check the username and password. |
| ModelArts.4126 | 400 | The account has been locked. | Wait until the account is unlocked and try again. |
| ModelArts.4128 | 400 | Do not use a weak password. | Configure a secure password. |
| ModelArts.4129 | 400 | An error occurred. The taskEntity of a recovery task cannot be null. | Check taskEntity and ensure it is not null. |
| ModelArts.4200 | 400 | The values of the request parameters are invalid. | Check whether the request parameters are correct. |
| ModelArts.4201 | 400 | The request URL does not contain a service ID. | Use a correct request URL. |
| ModelArts.4202 | 400 | The request is empty. | Ensure the request body is not empty. |
| ModelArts.4203 | 400 | The requested service has not been started. | Ensure the service is started. |
| ModelArts.4204 | 400 | You do not have the API OBT permission. | Obtain the API OBT permission. |
| ModelArts.4205 | 400 | A subdirectory must be specified as the dataset input or output path. | A subdirectory must be specified as the dataset input or output path. |
| ModelArts.4301 | 400 | The labeling job does not exist, and the task has been stopped. | Check the labeling job. |
| ModelArts.4311 | 400 | The OBS bucket does not exist. | Ensure that the bucket name is correct and that the bucket name exists in OBS. |
| ModelArts.4312 | 400 | Incorrect or invalid bucket name. | Ensure that the bucket name is correct and that the bucket name exists in OBS. |
| ModelArts.4313 | 400 | Invalid characters in the OBS path. | Ensure that the OBS path consists of valid characters, including digits, letters, hyphens (-), underscores (_), slashes (/), and Chinese characters. |
| ModelArts.4314 | 400 | OBS access error. | Ensure that you have the permission to access OBS and that the OBS path is valid. |
| ModelArts.4315 | 400 | The OBS path is invalid. | Ensure the data URL does not contain //. |
| ModelArts.4316 | 400 | OBS buckets are not supported. | Select a PFS bucket for the parallel file system. |
| ModelArts.4337 | 400 | An error occurred in OperationCenter, leading to a failure to send alarms to IES. | Check the alarms. |
| ModelArts.4338 | 400 | The dataset ID or labeling task ID does not exist. | Ensure that the input dataset ID or labeling task ID is correct. |
| ModelArts.4340 | 400 | No valid file exists in the import path. | Ensure that the file in the OBS path is valid. |
| ModelArts.4342 | 400 | Incorrect splitting for labeled samples. | Ensure that the labeled samples and labels meet splitting criteria. |
| ModelArts.4343 | 400 | Do not switch, import, synchronize, or publish a dataset version because there is an ongoing publish task. | Perform the operations after the ongoing publish task is complete. |
| ModelArts.4344 | 400 | No labeling task is allowed because the dataset is being deleted. | Ensure that the dataset ID is correct. |
| ModelArts.4345 | 400 | The HDFS file does not exist. | Ensure that the OBS path is correct and that the file is available in the OBS path. |
| ModelArts.4346 | 400 | Obtaining MRS clusters failed. | Check the MRS clusters. |
| ModelArts.4347 | 400 | Failed to obtain HDFS files. | Ensure that the OBS path is correct and that the files are available in the OBS path. |
| ModelArts.4349 | 400 | Do not switch, import, synchronize, or publish a dataset version because there is an ongoing version switching task. | Perform the operations after the ongoing version switching task is complete. |
| ModelArts.4350 | 400 | The value of work_path exceeded the limit. | Change the value of work_path to a valid one. |
| ModelArts.4351 | 400 | A dataset whose name is the value of dataset_name already exists. | Change the value of dataset_name. |
| ModelArts.4352 | 400 | The dataset ID does not exist. | Ensure that the imported dataset ID is correct. |
| ModelArts.4353 | 400 | The dataset version ID does not exist. | Check dataset version parameters. |
| ModelArts.4355 | 400 | A data synchronization task is being executed for the dataset. | Perform the operations after the ongoing data synchronization task is complete. |
| ModelArts.4356 | 400 | A data import task is being executed for the dataset. | Perform the operations after the ongoing data import task is complete. |
| ModelArts.4357 | 400 | Failed to parse the labeling file name. | Ensure that the file name in the OBS auto labeling result path is correct. |
| ModelArts.4358 | 400 | Invalid OBS export path. | Ensure that the export path is correct. |
| ModelArts.4359 | 400 | The export task ID does not exist. | Ensure that the export task ID is correct. |
| ModelArts.4361 | 400 | Failed to synchronize the auto labeling task result. | Ensure that the auto labeling task result is correct. |
| ModelArts.4362 | 400 | Failed to import data. | Ensure that the authentication information and the request parameters for creating an import task are correct. |
| ModelArts.4364 | 400 | The work_path subdirectory already exists in the dataset directory. | Ensure that the subdirectory in the dataset directory is correct. |
| ModelArts.4365 | 400 | The label set of the dataset is empty. | Create labels for the dataset. |
| ModelArts.4368 | 400 | Failed to parse the point cloud binary file. | Ensure that the point cloud binary file is not damaged. |
| ModelArts.4369 | 400 | Failed to parse the point cloud pre-labeling file. | Ensure that the point cloud pre-labeling file is correct. |
| ModelArts.4370 | 400 | Frequent dataset version creation. | Do not frequently create dataset versions. |
| ModelArts.4371 | 400 | The value of version_name is the same as an existing version. | Change the value of version_name. |
| ModelArts.4372 | 400 | No point cloud data image found. | Ensure that the point cloud data image is correct. |
| ModelArts.4374 | 400 | Invalid OBS path. | Ensure that the OBS path is correct and that the file is available in the OBS path. |
| ModelArts.4375 | 400 | Failed to parse the point cloud data image in OBS. | Ensure that the point cloud data image is correct. |
| ModelArts.4376 | 400 | The PCD attribute is not supported. | Check the point cloud data in PCD format. |
| ModelArts.4377 | 400 | Failed to parse the point cloud data in PCD format. | Ensure that the PCD file is valid. |
| ModelArts.4378 | 400 | Failed to parse the point cloud data in PCD format. | Ensure that the PCD file is correct. |
| ModelArts.4379 | 400 | The point cloud data format is not supported. | Ensure that the imported point cloud data is in BIN or PCD format. |
| ModelArts.4380 | 400 | Failed to parse the Kitti data. | Ensure that the data is correct. |
| ModelArts.4381 | 400 | Sample labeling is not allowed because a publish task is being executed in the dataset. | Wait until the publish task is complete. |
| ModelArts.4382 | 400 | Failed to generate a 2D image. | Ensure that the point cloud data is correct. |
| ModelArts.4384 | 400 | Invalid parameter. | Ensure that all mandatory parameters are included and valid. |
| ModelArts.4391 | 400 | An auto deploy task whose name is the task_name value already exists in the dataset. | Ensure that the task name is correct. |
| ModelArts.4392 | 400 | Failed to create or run the dataset. | Ensure that the parameters and task resources are correct. |
| ModelArts.4393 | 400 | The dataset task has been stopped. | Check the status of the dataset task with the specified ID. |
| ModelArts.4396 | 400 | Invalid parameter. | Ensure that the import task parameters are correct. |
| ModelArts.4398 | 400 | The system language is invalid. | Check whether the system language is supported. |
| ModelArts.4399 | 400 | The dataset type does not match the algorithm model. | Ensure that the algorithm model is correct. |
| ModelArts.4400 | 400 | Failed to obtain the schema information from the OBS directory. | Ensure that the CSV file in the OBS directory is correct. |
| ModelArts.4401 | 400 | Exporting data failed. The dataset file cannot be copied to the repository. | Take other measures to export data. |
| ModelArts.4404 | 400 | Failed to obtain the schema information from DLI. | Ensure that the request parameters are correct. |
| ModelArts.4405 | 400 | Labeled samples must be available for enabling auto labeling. | Add new labeled samples to the dataset. |
| ModelArts.4406 | 400 | The number of samples to be labeled for each label cannot be less than 5. | Ensure that each label has at least five samples. |
| ModelArts.4407 | 400 | The dataset must contain samples that have not been labeled. | Ensure that there are unlabeled samples in the dataset. |
| ModelArts.4408 | 400 | The label shape cannot be bounding box. | Ensure that the shape attribute is correct. |
| ModelArts.4409 | 400 | The number of tasks that are being executed in the dataset has reached the maximum allowed limit. | Try again later. |
| ModelArts.4410 | 400 | The label does not exist. | Ensure that the label name is correct. |
| ModelArts.4411 | 400 | The new label list contains existing label names. | Ensure that the label names are correct. |
| ModelArts.4412 | 400 | The label shortcut already exists. | Change the label shortcut. |
| ModelArts.4413 | 400 | The label attribute does not comply with specifications. | Ensure that the label attribute complies with specifications. |
| ModelArts.4414 | 400 | The entity label does not exist in the triplet label. | Ensure that the entity label in the triplet label is available. |
| ModelArts.4415 | 400 | Failed to delete the entity label because it is being used in the triplet label. | Wait until the label is not used in the triplet label and try again. |
| ModelArts.4416 | 400 | Failed to synchronize labels in the team labeling task. | Ensure that the synchronization task parameters are correct. |
| ModelArts.4417 | 400 | Failed to update the sample labels. | Ensure that the labels are correct. |
| ModelArts.4418 | 400 | Duplicate tag mask_gray_value. | Ensure that the tag mask_gray_value is correct. |
| ModelArts.4420 | 400 | The sample with the specified ID does not exist. | Ensure that the sample ID is correct. |
| ModelArts.4421 | 400 | Failed to upload the sample to the dataset. | Ensure that the uploaded sample type and data are correct. |
| ModelArts.4422 | 400 | The sample that is being imported already exists. | Enter that the imported sample is correct. |
| ModelArts.4423 | 400 | Incorrect size of the image obtained from the object detection dataset. | Manually set the image size. |
| ModelArts.4425 | 400 | The mask_gray_value value cannot be changed. | Ensure that the mask_gray_value value is not changed. |
| ModelArts.4426 | 400 | The label set of the dataset cannot be empty. | Create labels for the dataset. |
| ModelArts.4427 | 400 | The number of samples to be labeled for each label cannot be less than 5. | Ensure that each label has at least five samples. |
| ModelArts.4428 | 400 | The label attribute name already exists. | Configure another attribute name. |
| ModelArts.4429 | 400 | The label attribute value already exists. | Configure another attribute value. |
| ModelArts.4430 | 400 | The label attribute or value does not exist. | Check the label attribute and value. |
| ModelArts.4502 | 400 | The default IAM agency already exists. | Delete the IAM agency and create a new one. |
| ModelArts.4503 | 400 | Creating the DLI agency failed. | Check the DLI agency. |
| ModelArts.4506 | 400 | The sub-service does not exist. | Check whether the sub-service to be accessed is available. |
| ModelArts.4507 | 400 | The flavor code does not exist. | Internal error. Contact technical support. |
| ModelArts.4550 | 400 | An error occurred in clearing the workspace. | Handle carbon reader exceptions. |
| ModelArts.4551 | 400 | You do not have permission to delete workspace resources. | Check your permissions. |
| ModelArts.4552 | 400 | An error occurred in the ModelArts workspace. | Check identity authentication in the workspace. |
| ModelArts.4601 | 400 | The team ID does not exist. | Ensure that the team ID is correct. |
| ModelArts.4602 | 400 | A team whose name is the workforce_name value already exists. | Ensure that the workforce_name value is correct. |
| ModelArts.4603 | 400 | Failed to delete the team. | Check whether the team has been deleted. |
| ModelArts.4604 | 400 | The team member specified by work_id does not exist. | Ensure that the workforce_id and work_id values are correct. |
| ModelArts.4605 | 400 | The team member whose value is the email value already exists. | Ensure that the email value is correct. |
| ModelArts.4607 | 400 | Requesting to reset the password failed. | The username is incorrect, or the password reset email cannot be sent to the account. |
| ModelArts.4609 | 400 | Failed to change the account password. | Ensure that the new password complies with specifications. |
| ModelArts.4612 | 400 | The task ID does not exist. | Ensure that the task ID is correct. |
| ModelArts.4615 | 400 | The version cannot be switched because the team labeling task has not been completed. | Wait until the team labeling task is complete and try again. |
| ModelArts.4616 | 400 | There are too many unfinished tasks. | Finish tasks. |
| ModelArts.4617 | 400 | The team manager already exists. | Ensure that the roles of the team members are correct. |
| ModelArts.4618 | 400 | You cannot delete yourself from the team. | Ensure that the request parameters are correct. |
| ModelArts.4619 | 400 | No team labeling task whose ID is the workforce_task_id value is allowed. | Ensure that the workforce_task_id value is correct. |
| ModelArts.4620 | 400 | A team labeling task whose name is the task_name value already exists. | Ensure that the task_name value is correct. |
| ModelArts.4621 | 400 | The team labeling task cannot be started. | Check the task. |
| ModelArts.4622 | 400 | The number of groups has reached the maximum allowed limit. | Check whether the number of groups is less than the total number of samples. |
| ModelArts.4623 | 400 | Only one review task is allowed at a time. | Wait until all existing review tasks are complete and try again. |
| ModelArts.4624 | 400 | The member task is not checked. | Check the task. |
| ModelArts.4625 | 400 | There are no unchecked samples. | Obtain unchecked samples. |
| ModelArts.4627 | 400 | Frequent notification request submission. | Try again later. |
| ModelArts.4628 | 400 | The team member cannot be deleted because the labeling task has not been completed. | Notify the member to complete the task. |
| ModelArts.4631 | 400 | The task does not exist. | Check the task. |
| ModelArts.4633 | 400 | The IAM user has been associated. | Ensure the IAM user has not been associated. |
| ModelArts.4634 | 400 | Frequently resetting the password failed. | Request to reset the password up to once within 300s. |
| ModelArts.4635 | 400 | The IAM account has been associated. | Ensure the IAM account has not been associated. |
| ModelArts.4636 | 400 | The task does not exist. | Ensure the task is available. |
| ModelArts.4637 | 400 | Do not delete the default labeling task of a dataset. | When you create a dataset of the old version, the system automatically creates a labeling task for the dataset. If you delete the default labeling task, the dataset may become unavailable. To delete the task, delete the dataset. |
| ModelArts.4650 | 400 | Incorrect interactive_operations value. | Ensure that the interactive_operations value is correct. |
| ModelArts.4651 | 400 | Failed to read the sample from OBS. | Ensure that the sample in OBS is correct. |
| ModelArts.4654 | 400 | An error occurred during inference execution. | Check inference logs. |
| ModelArts.4656 | 400 | The sample is oversized. | Ensure the size of a sample is not larger than 12,582,912 bytes. |
| ModelArts.4700 | 400 | The task ID does not exist. | Ensure that the task ID is correct. |
| ModelArts.4701 | 400 | The dataset type does not support feature analysis. | Ensure that the dataset type is correct. |
| ModelArts.4702 | 400 | The dataset format does not support feature analysis. | Use the default dataset format. |
| ModelArts.4703 | 400 | Feature analysis cannot be performed because there is no labeled sample in the dataset. | Ensure that there are labeled samples in the dataset. |
| ModelArts.4704 | 400 | Feature analysis cannot be performed because a dataset version is being published. | Try again later. |
| ModelArts.4705 | 400 | The OBS file is oversized. | Use an image whose size is less than 12 MB. |
| ModelArts.4706 | 400 | Feature analysis cannot be performed because the dataset version is not in normal state. | Ensure that the current dataset version is in normal state. |
| ModelArts.4707 | 400 | Obtaining the temporary OBS download URL failed. | Ensure the OBS URL is correct. |
| ModelArts.4709 | 400 | A training task whose name is the name value already exists. | Ensure that the name value is correct in the request for creating in the task. |
| ModelArts.4710 | 400 | Failed to publish or export the dataset. | Ensure that the task export or publish parameters are correct. |
| ModelArts.4711 | 400 | Failed to publish because the dataset label samples do not meet splitting requirements. | Ensure that the number of dataset labels and the number of labeled samples meet the splitting requirements. |
| ModelArts.4712 | 400 | Failed to publish the dataset version. | Ensure that the task export or publish parameters are correct. |
| ModelArts.4714 | 400 | The number of dataset versions has reached the quota limit. | Ensure the number of dataset versions does not exceed the quota limit. |
| ModelArts.4715 | 400 | The data analysis result is incorrect. | Check the result of data analysis for handling OBS errors. |
| ModelArts.4716 | 400 | AI Gallery is not running properly. Calling the AI Gallery API getVersionDetail failed. | Rectify the fault. |
| ModelArts.4717 | 400 | AI Gallery failed to execute the fulfillment task. | Obtain details about the fulfillment task. |
| ModelArts.4760 | 400 | Encrypting data failed. | Check the input. |
| ModelArts.4800 | 400 | A labeling task whose name is the task_name value already exists. | Ensure that the task_name value is correct. |
| ModelArts.4801 | 400 | The labeling task specified by the ID does not exist. | Ensure that the imported task ID is correct. |
| ModelArts.4820 | 400 | The labeling task type does not support the operation. | Ensure that the labeling task type is correct. |
| ModelArts.4822 | 400 | At least two annotators are available in the team. | Check the number of annotators in the team. |
| ModelArts.4823 | 400 | No data can be imported to a table dataset version. | Ensure that the dataset type is correct. |
| ModelArts.4824 | 400 | Abnormal dataset version state. | Check the version publish state of the dataset. |
| ModelArts.4825 | 400 | No sample is available in the dataset version. | Check the version publish result of the dataset. |
| ModelArts.4827 | 400 | Failed to delete the dataset version because there is a labeling task based on the dataset version. | Check whether there is any labeling task that is created using the dataset version. |
| ModelArts.4828 | 400 | The version in the current state cannot be deleted. | Change the version state. |
| ModelArts.4851 | 400 | The version specified by version_id does not exist. | Ensure that the version_id value is correct. |
| ModelArts.4852 | 400 | An error occurred in downloading task version logs. | Check the training log URL. |
| ModelArts.4853 | 400 | The quota for data feature tasks is insufficient. | Delete unnecessary tasks. |
| ModelArts.4854 | 400 | The quota for data feature versions is insufficient. | Delete unnecessary versions. |
| ModelArts.4860 | 400 | The quota for real-time services is insufficient. | Check the remaining quota for real-time services. |
| ModelArts.4861 | 400 | The quota for batch services is insufficient. | Check the remaining quota for batch services. |
| ModelArts.4870 | 400 | An error occurred in HBase. | Rectify the fault in batch deletion. |
| ModelArts.4902 | 400 | The target app is not authorized. | Ensure AppCode is allowed to access the target service. |
| ModelArts.4903 | 400 | The app authentication API is not associated with a signature key. | Internal error. Contact technical support. |
| ModelArts.4904 | 400 | The app authentication API is not associated with the signature key. | Internal error. Contact technical support. |
| ModelArts.4905 | 400 | Checking the authorization request header failed. | Use the correct AppCode URL or contact technical support. |
| ModelArts.4907 | 400 | Submitting the training job failed. | Check whether the algorithm is available. |
| ModelArts.4909 | 400 | Executing the training job failed. | Check training logs to identify the failure cause. |
| ModelArts.4911 | 400 | Creating the model import task failed because the task ID is left blank. | Specify the task ID. |
| ModelArts.4913 | 400 | Executing the model import task failed due to task timeout. | Identify the failure cause of task timeout. |
| ModelArts.4915 | 400 | Creating the auto labeling task failed. | Identify the failure cause of task creation. |
| ModelArts.4917 | 400 | Executing the auto labeling task failed due to task timeout. | Identify the failure cause of task timeout. |
| ModelArts.4921 | 400 | Executing the import task failed. | Identify the failure cause. |
| ModelArts.4927 | 400 | Submitting hard example collection failed because the task ID is left blank. | Specify the task ID. |
| ModelArts.4929 | 400 | Collecting hard examples failed due to task timeout. | Identify the failure cause of task timeout. |
| ModelArts.4934 | 400 | The model is invalid. | Use a valid model. |
| ModelArts.4935 | 400 | Creating the medical task failed. | Identify the failure cause of task creation. |
| ModelArts.4951 | 400 | Creating the auto inference task failed. | Identify the failure cause of task creation. |
| ModelArts.4953 | 400 | Executing the auto inference task failed due to task timeout. | Identify the failure cause of task timeout. |
| ModelArts.4963 | 400 | Executing the auto grouping task failed due to task timeout. | Identify the failure cause of task timeout. |
| ModelArts.4991 | 400 | The specifications have exceeded the quota for free specifications. | Switch to billed specifications or wait until resources are released. |
| ModelArts.4992 | 400 | The resources have been sold out. | Use available resources. |
| ModelArts.4999 | 400 | An error occurred in the system. | Wait until the UI adapts to the new mechanism. |
| ModelArts.5011 | 400 | Invalid parameter. | Modify the parameter. |
| ModelArts.5012 | 400 | Invalid product attribute. | Modify the product attribute. |
| ModelArts.5016 | 400 | The product source model does not exist. | Select another source model. |
| ModelArts.5022 | 400 | The model type is not supported. | Select another source model. |
| ModelArts.5025 | 400 | Incorrect verification code. | Enter the correct verification code. |
| ModelArts.5026 | 400 | Verification code expired. | Obtain a new verification code. |
| ModelArts.5027 | 400 | The email address and verification code do not match. | Obtain a new verification code. |
| ModelArts.5038 | 400 | You have not obtained the verification code. | Specify your email address and obtain the verification code by email. |
| ModelArts.5041 | 400 | Duplicate version. | Refresh the page and try again. |
| ModelArts.5042 | 400 | The order has been paid. | The order has been paid. Do not pay again. |
| ModelArts.5047 | 400 | Duplicate HiLens name. | Enter another product name. |
| ModelArts.5048 | 400 | Duplicate HiLens version. | Select another version. |
| ModelArts.5049 | 400 | Incorrect HiLens skill. | Select the correct HiLens skill. |
| ModelArts.5051 | 400 | The HiLens skill is currently unavailable. Publish the skill in HiLens Studio. | Select the correct HiLens skill. |
| ModelArts.5052 | 400 | You do not have the agency permission. | Set an agency and try again. |
| ModelArts.5061 | 400 | The size of the image is too large. | Please upload an image smaller than 7 MB. |
| ModelArts.5062 | 400 | The number of the images uploaded today has reached the limit. | Please upload the image the next day. |
| ModelArts.5063 | 400 | Illegal image or image name. | Please Upload a correct image file. |
| ModelArts.5064 | 400 | Maximum upload size exceeded of HTTP request. | Please reduce the file size and upload it again. |
| ModelArts.5070 | 400 | The activity is in progress. | Activity is in progress, can't delete. |
| ModelArts.5071 | 400 | The activity is not start. | Activity that have not started cannot be registered. |
| ModelArts.5072 | 400 | The activity has end. | Activity that have ended cannot be registered. |
| ModelArts.5073 | 400 | The activity has registed. | The activity has already been registered. Do not register again. |
| ModelArts.5075 | 400 | The license is already expired. | Please purchase quotas again. |
| ModelArts.5076 | 400 | The license remaining is insufficient. | Please purchase quotas in time. |
| ModelArts.5077 | 400 | The consumption is expired or expire soon. | Please purchase quotas in time. |
| ModelArts.5303 | 400 | Empty source data. | Select other source data. |
| ModelArts.5304 | 400 | The number of files has reached the maximum allowed limit. | Select other source data or reduce the data volume. |
| ModelArts.5305 | 400 | The file size has reached the maximum allowed limit. | Select other source data or reduce the data volume. |
| ModelArts.5306 | 400 | The file depth has reached the maximum allowed limit. | Select other source data or reduce the data depth. |
| ModelArts.5309 | 400 | Only edge VAS can be published. | Select the edge VAS. |
| ModelArts.5312 | 400 | Only market VAS can be published. | Select the market VAS. |
| ModelArts.5313 | 400 | Only published VAS is allowed. | Select the published VAS. |
| ModelArts.5314 | 400 | Only Closed Beta Test VAS can be published. | Select the Closed Beta Test VAS. |
| ModelArts.5315 | 400 | This request is repeated submit. | Do not submit the request again. |
| ModelArts.6301 | 400 | The instance already exists. | Enter another instance name. |
| ModelArts.6302 | 400 | The maximum number of instances has been reached. | Delete unnecessary instances. |
| ModelArts.6303 | 400 | This field does not support sorting. | Delete the field from the sorting parameters. |
| ModelArts.6304 | 400 | Failed to delete the instance in the running state. | Refresh the page. Stop the instance and then delete it. |
| ModelArts.6305 | 400 | The instance is in the running state. | Do not start it again. |
| ModelArts.6306 | 400 | Other operations cannot be performed because the instance is being started. | Perform other operations later. |
| ModelArts.6307 | 400 | The instance has been stopped. | Refresh the page and view the instance state. |
| ModelArts.6308 | 400 | The instance is being stopped. | Refresh the page and view the instance state. |
| ModelArts.6309 | 400 | The instance does not exist. | Ensure that the instance has been deleted. |
| ModelArts.6316 | 400 | Incorrect parameters during instance creation. | Add the storage parameter. |
| ModelArts.6317 | 400 | Incorrect parameters during instance creation. | Add the path parameter. |
| ModelArts.6318 | 400 | Incorrect parameters during instance creation. | Ensure that the value of the path parameter ends with a slash (/). |
| ModelArts.6319 | 400 | The AK/SK have not been configured in the global settings of ModelArts. | Configure the AK/SK in the global settings of ModelArts. |
| ModelArts.6320 | 400 | OBS access error. | Ensure that the OBS path is correct. |
| ModelArts.6323 | 400 | The flavor is not supported. | Ensure that the flavor is correctly configured. |
| ModelArts.6324 | 400 | The storage type is not supported. | Ensure that the storage type is correctly configured. |
| ModelArts.6326 | 400 | The instance has been frozen. | Check the account balance and top up the account. |
| ModelArts.6327 | 400 | The instance is not in the running state. | Refresh the page and try again. |
| ModelArts.6328 | 400 | You do not have permission to use the flavor. | Contact technical support. |
| ModelArts.6329 | 400 | The flavor is sold out. | Use another flavor or try again later. |
| ModelArts.6330 | 400 | The types are not matched. | Ensure that the flavor type matches the profile type. |
| ModelArts.6331 | 400 | The EVS disk size exceeds the upper limit. | Check the EVS disk size. |
| ModelArts.6332 | 400 | Parameter type error. | Ensure that the parameter type meets the requirements. |
| ModelArts.6333 | 400 | Notebook instance fault. | The instance is recovering. Try again later. |
| ModelArts.6334 | 400 | The description parameter is incorrect. | Enter a valid description value. |
| ModelArts.6335 | 400 | Parameter missing. | Ensure that the corresponding parameter is available. |
| ModelArts.6336 | 400 | Incorrect parameter value. | Ensure that the corresponding parameter is correct. |
| ModelArts.6341 | 400 | The Git repository does not exist or has been deleted. | Check the corresponding parameter. |
| ModelArts.6343 | 400 | The Git repository already exists. | Check the corresponding parameter. |
| ModelArts.6344 | 400 | Failed to delete the repository. | Delete the corresponding notebook instance first. |
| ModelArts.6345 | 400 | The Git repository cannot be used for OBS instances. | Use notebook instances of the EVS type. |
| ModelArts.6346 | 400 | This parameter cannot be modified. | Check the corresponding parameter and ensure that the automatic end time is later than the current time. |
| ModelArts.6347 | 400 | Failed to modify the parameter. | Check the corresponding parameter. |
| ModelArts.6348 | 400 | The description parameter is missing. | Configure the duration parameter. |
| ModelArts.6349 | 400 | The value of duration parameter exceeds the threshold. | Configure the duration parameter. |
| ModelArts.6350 | 400 | Access to OBS is rejected. | Ensure that the AK/SK is correct and you have the permission to access OBS. |
| ModelArts.6353 | 400 | Incorrect AK/SK. | Ensure that the AK/SK in the global settings of ModelArts is correct. |
| ModelArts.6354 | 400 | Incorrect AK/SK. | Ensure that the AK/SK in the global settings of ModelArts is correct. |
| ModelArts.6355 | 400 | Resources in the dedicated resource pool are being initialized. | Try again later. |
| ModelArts.6357 | 400 | The operation is not allowed. | Try again later. |
| ModelArts.6358 | 400 | The OBS path parameter is incorrect. | Ensure that the path parameter is correct. |
| ModelArts.6360 | 400 | Failed to start the notebook due to insufficient background resources. Try again later. | Try again later or contact technical support. |
| ModelArts.6361 | 400 | Internal error. | System error. Contact technical support. |
| ModelArts.6371 | 400 | Notebook instances support only standard OBS buckets. | Use standard OBS buckets. |
| ModelArts.6374 | 400 | The authentication type can only be AK/SK or agency. | Ensure that the authentication type is AK/SK or agency. |
| ModelArts.6376 | 400 | The IAM agency does not exist. | Ensure that the agency exists on IAM. |
| ModelArts.6377 | 400 | The user ID cannot be left blank. | Ensure that the user ID parameter is available. |
| ModelArts.6378 | 400 | The agency name cannot be left blank. | Ensure that the agency name parameter is available. |
| ModelArts.6379 | 400 | No agency is created in the global settings. | Create an agency in the global settings. |
| ModelArts.6400 | 400 | Invalid request payload {0}, please check. | Check the request body. |
| ModelArts.6528 | 400 | The EVS disk has been sold out. | Try again later or contact technical support. |
| ModelArts.6600 | 400 | Failed to verify the parameters. | Ensure that the parameter is valid. |
| ModelArts.6651 | 400 | Unsupported project objects. | Ensure that the project object is supported. |
| ModelArts.6652 | 400 | Failed to delete the project resources. | Delete the datasets and notebook instances under the project and ensure that all training jobs have been completed. |
| ModelArts.6690 | 400 | The image size exceeds 8 MB. | Ensure that the image size does not exceed 8 MB. |
| ModelArts.6716 | 400 | The specified flavor {0} is already sold out. | Select another flavor or contact technical support. |
| ModelArts.6737 | 400 | Conflict tag {0} for image {1}, tag cannot be duplicated. | Enter a proper image tag. |
| ModelArts.6763 | 400 | Cannot manage the pool, The cluster version is earlier than v1.15. | Please upgrade the cluster version. |
| ModelArts.6771 | 400 | Cannot register the image since the size of the registered image {0}/{1}:{2} is {3} bytes, which has reached the maximum of {4} bytes. If the size of the image is too large, the image will fail to be decompressed. | Check the image size. |
| ModelArts.6782 | 400 | Mounting OBS bucket or folder does not support in current authentication mode, add AK/SK in ModelArts global settings to enabled it. | Please add AK/SK to ModelArts Global Settings. |
| ModelArts.6789 | 400 | The current user does not have the permission to use the SSH key pair {0}, please update the key pair of the instance and try again. | Update the key pair of the instance and restart the instance. |
| ModelArts.6792 | 400 | Instance {0} does not support to update flavor to {1}, please try another flavor. | Select another flavor. |
| ModelArts.6797 | 400 | Specified image {0} cannot be found. | Check the image access permission. |
| ModelArts.6870 | 400 | Specified flavor {0} does not support current instance feature {1}. | Select a proper flavor. |
| ModelArts.7002 | 400 | Workspace authentication error. | Contact the administrator to check whether the user has permissions on the workspace. |
| ModelArts.7003 | 400 | IAM permissions are incorrect. | Add the IAM permissions based on the error message. |
| ModelArts.7004 | 400 | You are not allowed to create resources when a workspace is in the normal state, for example, a deleted or failed workspace. | Create resources in a normal workspace. |
| ModelArts.7005 | 400 | The workspace does not exist. | Ensure that the transferred workspace ID exists. |
| ModelArts.7006 | 400 | The number of workspaces exceeds the upper limit. | Delete unnecessary workspaces. |
| ModelArts.0112 | 401 | The user role is not allowed to execute the policy. | Check user role permissions. |
| ModelArts.0201 | 401 | The token is empty. | Add a correct token in the request header. |
| ModelArts.0202 | 401 | The token has expired. | Use a valid token. |
| ModelArts.0203 | 401 | The token cannot be parsed. | Use a valid token. |
| ModelArts.0204 | 401 | Parsing the token failed. | Use a valid token. |
| ModelArts.0205 | 401 | The authorization request header is missing. | Use the correct AppCode URL or contact technical support. |
| ModelArts.0206 | 401 | The authorization request header is in an incorrect format. | Use the correct AppCode URL or contact technical support. |
| ModelArts.0207 | 401 | Add project information to the token. | Add project information to the token. |
| ModelArts.0208 | 401 | Checking the authorization request header failed. | Use the correct AppCode URL or contact technical support. |
| ModelArts.0209 | 401 | The appId request header is missing. | Use the correct APIG URL. |
| ModelArts.0210 | 401 | The apiId request header is missing. | Use the correct APIG URL. |
| ModelArts.0212 | 401 | The token does not contain any project information. | Use a project-level token. |
| ModelArts.0428 | 401 | The user authorization does not exist. | Check whether the user agency is authorized. |
| ModelArts.3801 | 401 | The user certificate does not exist. | Add the AK/SK again. |
| ModelArts.4117 | 401 | User is unverified. | Please check the user has been authorized by IAM. |
| ModelArts.4119 | 401 | The project ID in the token is left blank. | Add the correct project ID in the token. |
| ModelArts.4127 | 401 | The token authentication has expired. | Obtain the user token again. |
| ModelArts.4201 | 401 | The token is invalid. | Check the token of the account to which the user belongs. |
| ModelArts.4203 | 401 | You do not have the access permission. | Ensure you have the access permission. |
| ModelArts.4504 | 401 | IAM error. | Ensure that the AK/SK or token is correct. |
| ModelArts.4505 | 401 | No operation is allowed on the IAM user list. | Do not perform operations on the IAM user list. |
| ModelArts.4506 | 401 | Checking the IAM service ticket failed. | Check the IAM service ticket. |
| ModelArts.4626 | 401 | Updating the team or team manager failed. | Identify the failure cause. |
| ModelArts.4629 | 401 | Deleting a member failed. | Identify the failure cause. |
| ModelArts.4630 | 401 | The user does not have permission to perform the operation. | Ensure the user has permission to perform the operation. |
| ModelArts.4632 | 401 | The member has not been registered. | Ensure the member is registered. |
| ModelArts.4713 | 401 | This operation is not allowed because there are uncompleted asynchronous tasks of dataset hashing. | Ensure all asynchronous tasks of dataset hashing are complete. |
| ModelArts.4750 | 401 | An error occurred in reading files from OBS. | Identify the failure cause. |
| ModelArts.4804 | 401 | The team member failed to create a label task. | Do not create a label task as a team member. |
| ModelArts.4826 | 401 | OBS KMS encryption buckets are not supported. | Do not use OBS KMS encryption buckets. |
| ModelArts.4901 | 401 | Preparing a training job failed. | Authorizing onObs failed. Check the IAM proxy or OBS. |
| ModelArts.4961 | 401 | Submitting an auto grouping job failed. | Authorizing onObs failed. Check the IAM proxy or OBS. |
| ModelArts.5001 | 401 | The token does not exist. | Add the token and try again. |
| ModelArts.5002 | 401 | Invalid token. | Obtain a token and try again. |
| ModelArts.5056 | 401 | You have not subscribed to HiLens. | Log in to the HiLens management console and subscribe to the service. |
| ModelArts.5402 | 401 | Enterprise certification is required first. | Please perform enterprise authentication first. |
| ModelArts.6201 | 401 | The user account is frozen. | Check the account balance and top up the account. |
| ModelArts.6203 | 401 | The user account is restricted. | Check the account balance and top up the account. |
| ModelArts.6608 | 401 | Failed to obtain the user information. | Refresh the user information. |
| ModelArts.6620 | 401 | Invalid user token. | Refresh the user token. |
| ModelArts.0108 | 403 | You do not have permission to perform {0}. | Check whether you are authorized to perform operations on OBS or APIs. |
| ModelArts.0112 | 403 | The permission on the workspace is restricted. | Ensure that you have the permission on the workspace. |
| ModelArts.0203 | 403 | Invalid token. | Obtain a new token and try again. |
| ModelArts.0206 | 403 | Invalid AK/SK. | Check whether the token is valid. |
| ModelArts.0210 | 403 | The project ID in the request URL and the token do not match. | Use the correct project ID to generate a token. |
| ModelArts.2784 | 403 | Invalid token. | Check the request token. |
| ModelArts.2785 | 403 | You cannot use ModelArts because you have not authorized ModelArts. | Please go to the Settings page to authorize ModelArts. |
| ModelArts.2852 | 403 | Federation participant does not have permission to do this. | Contact the federation owner to do this. |
| ModelArts.3010 | 403 | You do not have the permission to copy model {0}. | Check whether the entered token or model ID is correct. |
| ModelArts.3075 | 403 | Failed to create a new version because model {0} has been subscribed. | No new version can be created for a subscribed model. |
| ModelArts.3555 | 403 | You do not have the permission to access the ECS. | Authorize access to the ECS and try again. |
| ModelArts.3936 | 403 | The API {ID} that supports application authentication does not belong to the service {ID}. | Check the request parameter or contact service O&M personnel. |
| ModelArts.4102 | 403 | The cloud service proxy token does not contain the te_agency role. | Internal error. Contact technical support. |
| ModelArts.4116 | 403 | User has been owed, please check the account status and balance. | Please check account balance. |
| ModelArts.4118 | 403 | User has been suspended, please check the account balance. | Please check the account balance. |
| ModelArts.4310 | 403 | You do not have permission to access OBS. | Grant the permission to access OBS. |
| ModelArts.4335 | 403 | Invalid IAM agency. | Check the IAM permission. |
| ModelArts.4336 | 403 | Restricted user permission. | Check the user permission. |
| ModelArts.4348 | 403 | Failed to create the agency for checking DLI. | Check the agency permission for checking DLI. |
| ModelArts.4419 | 403 | The size of the file imported from OBS or to be parsed has reached the maximum allowed limit. | Ensure that the file is correct. |
| ModelArts.4500 | 403 | The number of IAM agencies exceeded the upper limit. | Delete unused IAM agencies. |
| ModelArts.4501 | 403 | Failed to create the IAM agency. | Ensure that you have permission to create an IAM agency. |
| ModelArts.4600 | 403 | The team member cannot perform the operation. | Check whether the team member has permission to perform the operation. |
| ModelArts.4613 | 403 | Failed to obtain the task result because the task execution has not been completed. | Try again later. |
| ModelArts.4803 | 403 | Failed to delete data because the labeling task in the dataset has not been completed. | Ensure that all labeling tasks in the dataset are complete. |
| ModelArts.4821 | 403 | The auto labeling task cannot be started because a labeling task is being published. | Try again after the labeling task is published. |
| ModelArts.4850 | 403 | Failed to delete the task because the processor task is being initialized. | Check the task status. |
| ModelArts.5013 | 403 | You have not registered with AI Gallery. | Publish a product in AI Gallery for registration. |
| ModelArts.5014 | 403 | You do not have permission to access the resource. | Access other resources. |
| ModelArts.5017 | 403 | Suspended account. | Ensure that the account is not restricted and try again. |
| ModelArts.5040 | 403 | The resource usage has reached the maximum allowed limit. | Wait until the system is idle and try again. |
| ModelArts.5043 | 403 | Failed to submit the contest. | System error. Contact technical support. |
| ModelArts.5045 | 403 | Send verify code failed. | Please click to send the verification code again later. |
| ModelArts.5053 | 403 | The product has been reclaimed. | Select another product. |
| ModelArts.5054 | 403 | At least one available version is required for the product. | Perform other operations. |
| ModelArts.5055 | 403 | The subscription has expired. | Initiate a new subscription. |
| ModelArts.5057 | 403 | The free package has been sold out. | Select another package. |
| ModelArts.6653 | 403 | You are not authorized to operate the project. | Contact the project owner to obtain the authorization. |
| ModelArts.2786 | 404 | The project ID (%s) in the request does not match that(%s) in the token. | Change the request token or change the project ID in the request. |
| ModelArts.2836 | 404 | Path not found. | Please confirm that the PATH is correct |
| ModelArts.2881 | 404 | ImageSaveJob is not exist | Please check task_id |
| ModelArts.2890 | 404 | Pool (%s) does not exist | Please check whether the pool exists |
| ModelArts.3001 | 404 | Model {0} does not exist. | Check whether the entered model ID is correct. |
| ModelArts.3003 | 404 | Failed to obtain the model name list. | Check whether the account is correct. |
| ModelArts.3019 | 404 | Input/Output mode {0} does not exist. | Change the input/output mode. |
| ModelArts.3021 | 404 | Template {0} does not exist. | Select another template. |
| ModelArts.3071 | 404 | Subscription {0} does not exist. | Subscribe to the model and try again. |
| ModelArts.3080 | 404 | Model optimization task {0} does not exist. | The task is unavailable. |
| ModelArts.3502 | 404 | The service {name} does not exist. | Ensure that the service name is correct. |
| ModelArts.3507 | 404 | The model {ID} does not exist. | Ensure that the model ID is correct. |
| ModelArts.3923 | 404 | The application {ID} does not exist. | Ensure that the application ID is correct. |
| ModelArts.3935 | 404 | The API {ID} that supports application authentication does not exist. | Ensure that the interface ID is correct. |
| ModelArts.4204 | 404 | The API does not exist. | Use an available API. |
| ModelArts.4901 | 404 | The app authentication API does not exist. | Ensure the app URL is correct. |
| ModelArts.5058 | 404 | The object does not exist. | Select another object. |
| ModelArts.6623 | 404 | Failed to find the corresponding dataset. | Ensure that the dataset already exists. |
| ModelArts.6624 | 404 | Failed to find the corresponding storage path. | Ensure that the storage path already exists. |
| ModelArts.6650 | 404 | Failed to find the corresponding project. | Ensure that the project already exists. |
| ModelArts.2803 | 405 | Method not allowed. | Please confirm that the HTTP Method is correct |
| ModelArts.4205 | 408 | Accessing the backend server timed out. | Try again later. |
| ModelArts.6100 | 408 | Timeout. | System error. Contact technical support. |
| ModelArts.2796 | 409 | The job cannot be terminated. | Check whether the job status is valid. |
| ModelArts.2813 | 409 | The job cannot be restarted. | Check whether the action type is valid. |
| ModelArts.2878 | 409 | Job status changed | Please try again later. |
| ModelArts.3002 | 409 | Model ({0}, {1}) already exists. | Change the model name or version and try again. |
| ModelArts.3020 | 409 | Input/Output mode {0} already exists. | Change the input/output mode. |
| ModelArts.3022 | 409 | Template {0} already exists. | Select another template. |
| ModelArts.3073 | 409 | Model {0} already exists. | Do not subscribe to another model with the same name. |
| ModelArts.3503 | 409 | The service {name} already exists. | Change the service name and try again. |
| ModelArts.3929 | 409 | Failed to create the application. Fault cause: {fault cause}. | Locate the fault based on the failure cause. |
| ModelArts.5015 | 409 | The product is being reviewed. | Perform operations after the review is complete. |
| ModelArts.5044 | 409 | Failed to perform the operation. | Try again later. |
| ModelArts.4104 | 413 | The size of the request body is invalid. | Use a request body smaller than 12 MB. |
| ModelArts.6654 | 417 | A project with the same name already exists. | Use another project name. |
| ModelArts.2799 | 429 | services too many requests | Please try again later |
| ModelArts.4206 | 429 | The maximum number of requests has been reached. | Try again later. |
| ModelArts.4395 | 429 | Frequent dataset or labeling task creation in a unit time. | Try again later. |
| ModelArts.6101 | 429 | The system is busy. | The system is busy. Please try again. If the retry still fails, contact technical support. |
| ModelArts.0010 | 500 | Internal error. | Contact R&D and O&M personnel. |
| ModelArts.0109 | 500 | Unauthorized account. | Only the administrator can call alarm APIs. |
| ModelArts.2950 | 500 | Unknown error. | System error. Contact technical support. |
| ModelArts.2951 | 500 | Dataset service error. | System error. Contact technical support. |
| ModelArts.2952 | 500 | Database service error. | System error. Contact technical support. |
| ModelArts.2953 | 500 | IAM service error. | System error. Contact technical support. |
| ModelArts.2954 | 500 | Workspace service error. | System error. Contact technical support. |
| ModelArts.2955 | 500 | AOM service abnormal | System error. Contact technical support. |
| ModelArts.2956 | 500 | AIG service abnormal | System error. Contact technical support. |
| ModelArts.2957 | 500 | SMN service abnormal | System error. Contact technical support. |
| ModelArts.2958 | 500 | OBS service abnormal | System error. Contact technical support. |
| ModelArts.2959 | 500 | MAOS service abnormal | System error. Contact technical support. |
| ModelArts.3006 | 500 | Failed to publish the model. | The model metadata failed to be stored to the database. Contact R&D and O&M personnel. |
| ModelArts.3009 | 500 | Failed to delete model {0} because it has been deployed as a service. | Delete the deployed service and try again. |
| ModelArts.3043 | 500 | User {0} does not have the obs:object:PutObjectAcl permission. | Add the permission and try again. |
| ModelArts.3044 | 500 | Failed to import model file {0}. | Ensure that the file is at most 20 GB in size. |
| ModelArts.3045 | 500 | Parameter {0} is left blank. | Check the parameter setting as prompted. |
| ModelArts.3047 | 500 | Failed to convert model {0}. | ExeML models cannot be converted. |
| ModelArts.3048 | 500 | Failed to convert model {0} because the model status is abnormal. | Convert the model after the model status changes to normal. |
| ModelArts.3049 | 500 | Models of other users cannot be converted. | You can only convert your models. |
| ModelArts.3050 | 500 | Failed to obtain the temporary user certificate. | Check whether the token is valid. |
| ModelArts.3052 | 500 | Chip type {0} is not supported. | Check whether the chip is of Ascend, GPU, Arm, or general type. |
| ModelArts.3053 | 500 | Model type {0} is not supported. | This type of model is not supported. |
| ModelArts.3054 | 500 | Task {0} does not exist. | The task is unavailable. |
| ModelArts.3055 | 500 | Failed to delete task {0} because it is running. | Delete the task after it is complete. |
| ModelArts.3056 | 500 | Task name {0} does not comply with specifications. | Ensure that a task name starts with a lowercase letter, ends with a lowercase letter or digit, and contains 2 to 24 characters, including lowercase letters, digits, and hyphens (-). |
| ModelArts.3057 | 500 | Task description {0} does not comply with specifications. | Ensure that task description contains 1 to 100 characters and cannot contain the following characters: &,!\"<>=. |
| ModelArts.3058 | 500 | Task input {0} does not comply with specifications. | Perform operations according to the error message. |
| ModelArts.3059 | 500 | Task output {0} does not comply with specifications. | Ensure that the task output is a valid HTTP or HTTPS address. |
| ModelArts.3060 | 500 | Advanced task option {0} does not comply with specifications. | Ensure that the advanced option does not contain Chinese characters or the following characters: (|)&$?<>. Ensure that the value is less than 4000. |
| ModelArts.3061 | 500 | Log parameters of task {0} do not comply with specifications. | Ensure that the offset or lines value is greater than or equal to 0. |
| ModelArts.3062 | 500 | Task {0} already exists. | Change the name and try again. |
| ModelArts.3064 | 500 | Deep learning framework {0} is not supported. | This type of framework is not supported. |
| ModelArts.3065 | 500 | Failed to update runtime because the model image is being created. | Wait until the image is created. |
| ModelArts.3301 | 500 | Failed to create the image. | Check the image, or contact R&D and O&M personnel to rectify the fault. |
| ModelArts.3501 | 500 | Failed to deploy the service. | Contact service O&M personnel. |
| ModelArts.3504 | 500 | Failed to delete the service. | Contact service O&M personnel. |
| ModelArts.3505 | 500 | Failed to query the service. | Contact service O&M personnel. |
| ModelArts.3506 | 500 | Failed to update the service. | Contact service O&M personnel. |
| ModelArts.3508 | 500 | Failed to obtain the service monitoring information. | Contact service O&M personnel. |
| ModelArts.3509 | 500 | Failed to query the node. | Contact service O&M personnel. |
| ModelArts.3511 | 500 | Failed to query the edge label. | Contact service O&M personnel. |
| ModelArts.3537 | 500 | Failed to process the CBC request. | Contact service O&M personnel. |
| ModelArts.3539 | 500 | Failed to initialize the service URL {URL}. | Ensure that the service URL is correct. |
| ModelArts.3543 | 500 | The CBC request is invalid. | Try again or contact service O&M personnel. |
| ModelArts.3546 | 500 | Failed to create the dedicated resource pool. | Contact service O&M personnel. |
| ModelArts.3579 | 500 | Failed to query the model information. | Contact service O&M personnel. |
| ModelArts.3581 | 500 | Failed to create the edge certificate. | Contact service O&M personnel. |
| ModelArts.3801 | 500 | Failed to obtain the template AK/SK due to an invalid token. | Obtain a new token and try again. |
| ModelArts.3802 | 500 | Failed to create the API group {name}. Fault cause: {fault cause}. | Locate the fault based on the failure cause. |
| ModelArts.3803 | 500 | Failed to register the API {name}. Fault cause: {fault cause}. | Locate the fault based on the failure cause. |
| ModelArts.3804 | 500 | Failed to upload the file to OBS. | Contact R&D and O&M personnel. |
| ModelArts.3805 | 500 | Failed to create the AI service {name}. Fault cause: {fault cause}. | Locate the fault based on the failure cause. |
| ModelArts.3806 | 500 | Failed to update the AI service {name}. Fault cause: {fault cause}. | Locate the fault based on the failure cause. |
| ModelArts.3807 | 500 | Failed to delete the AI service {name}. Fault cause: {fault cause}. | Locate the fault based on the failure cause. |
| ModelArts.3808 | 500 | Failed to create the sub-service {name}. Fault cause: {fault cause}. | Locate the fault based on the failure cause. |
| ModelArts.3809 | 500 | Failed to update the sub-service {name}. Fault cause: {fault cause}. | Locate the fault based on the failure cause. |
| ModelArts.3810 | 500 | Failed to create the agency. Fault cause: {fault cause}. | Locate the fault based on the failure cause. |
| ModelArts.3819 | 500 | Failed to delete the service agency definition. | Contact service O&M personnel. |
| ModelArts.3858 | 500 | Failed to bind task type to API {ID}. Fault cause: {fault cause}. | Locate the fault based on the failure cause. |
| ModelArts.3859 | 500 | Failed to unbind the task type from API {ID}. Fault cause: {fault cause}. | Locate the fault based on the failure cause. |
| ModelArts.3860 | 500 | Failed to create the task type. Fault cause: {fault cause}. | Locate the fault based on the failure cause. |
| ModelArts.3861 | 500 | Failed to update the task. Fault cause: {fault cause}. | Locate the fault based on the failure cause. |
| ModelArts.3891 | 500 | Failed to operate the serverless cluster. Fault cause: {fault cause}. | Locate the fault based on the failure cause. |
| ModelArts.3893 | 500 | Failed to forward the CBC request to the cloud service. | Contact service O&M personnel. |
| ModelArts.3901 | 500 | License ID {0} does not exist. | Check whether the license ID is valid. |
| ModelArts.3902 | 500 | Failed to obtain the license because {Reason}. | Locate the fault based on the failure cause. |
| ModelArts.3903 | 500 | Failed to renew the license because {Reason}. | Locate the fault based on the failure cause. |
| ModelArts.3904 | 500 | Failed to report the used quota because {Reason}. | Locate the fault based on the failure cause. |
| ModelArts.3905 | 500 | Failed to obtain the app key. | Contact R&D and O&M personnel. |
| ModelArts.3906 | 500 | Failed to create the license because {Reason}. | Locate the fault based on the failure cause. |
| ModelArts.3907 | 500 | Failed to delete the license because {Reason}. | Locate the fault based on the failure cause. |
| ModelArts.3908 | 500 | Failed to obtain CBC resources. | Check the license ID or the associated license configuration. |
| ModelArts.3909 | 500 | Failed to access CBC. | Contact R&D and O&M personnel. |
| ModelArts.3910 | 500 | Failed to authorize CBC operations because {Reason}. | Locate the fault based on the failure cause. Renewal authentication fails because cloudservicetype is not provided. Unsubscription authentication fails because an instance is being deployed. |
| ModelArts.3921 | 500 | Failed to register the API that supports application authentication. Fault cause: {fault cause}. | Locate the fault based on the failure cause. |
| ModelArts.3924 | 500 | Failed to create the AppCode of the application {ID}. Fault cause: {fault cause}. | Locate the fault based on the failure cause. |
| ModelArts.3925 | 500 | Failed to delete API {ID} that supports application authentication. Fault cause: {fault cause}. | Locate the fault based on the failure cause. |
| ModelArts.3926 | 500 | Failed to reset the private key of the application {ID}. Fault cause: {fault cause}. | Locate the fault based on the failure cause. |
| ModelArts.3927 | 500 | Failed to reset the AppCode of the application {ID}. Fault cause: {fault cause}. | Locate the fault based on the failure cause. |
| ModelArts.3928 | 500 | Failed to obtain information about the API that supports application authentication. Fault cause: {fault cause}. | Locate the fault based on the failure cause. |
| ModelArts.3932 | 500 | Failed to obtain the application information. Fault cause: {fault cause}. | Locate the fault based on the failure cause. |
| ModelArts.3933 | 500 | Failed to delete the application {ID}. Fault cause: {fault cause}. | Locate the fault based on the failure cause. |
| ModelArts.3934 | 500 | Failed to delete the AppCode of the application {ID}. Fault cause: {fault cause}. | Locate the fault based on the failure cause. |
| ModelArts.3937 | 500 | Failed to authorize the API to the application. Fault cause: {fault cause}. | Locate the fault based on the failure cause. |
| ModelArts.3938 | 500 | Failed to cancel the authorization from the API to the application. Fault cause: {fault cause}. | Locate the fault based on the failure cause. |
| ModelArts.4105 | 500 | An exception occurred when obtaining the temporary AK/SK. | Internal error. Contact technical support. |
| ModelArts.4106 | 500 | Obtaining the OBS agency failed. | Authorize the OBS agency. |
| ModelArts.4204 | 500 | Multiple APIs matched. | Ensure no conflict occurs in API planning. |
| ModelArts.4301 | 500 | Obtaining the token of the cloud service administrator failed. | Internal error. Contact technical support. |
| ModelArts.4302 | 500 | Accessing the service is rejected. | Ensure the service to be accessed is running properly. |
| ModelArts.4354 | 500 | The number of created datasets has reached the maximum allowed limit. | Delete unused datasets or apply for a higher quota. |
| ModelArts.4360 | 500 | Failed to synchronize the data source. | Check the synchronization task status and result. |
| ModelArts.4367 | 500 | Failed to delete the dataset. | Check the dataset status. |
| ModelArts.4373 | 500 | Failed to create the dataset migration task. | Check whether the source dataset of the migration task is valid. |
| ModelArts.4424 | 500 | Failed to delete the dataset sample. | Ensure that the sample to be deleted is correct and that there is unfinished import or synchronization task. |
| ModelArts.4503 | 500 | The service does not exist. | Ensure the service to be accessed is available. |
| ModelArts.4505 | 500 | Internal server error. | Ensure the service to be accessed is running properly. |
| ModelArts.4614 | 500 | Failed to run the task. | Check the execution result of the processor task. |
| ModelArts.4801 | 500 | Obtaining service instances for Consul failed. | Internal error. Contact technical support. |
| ModelArts.5000 | 500 | Internal error. | System error. Contact technical support. |
| ModelArts.5003 | 500 | Failed to access IAM. | System error. Contact technical support. |
| ModelArts.5004 | 500 | Failed to access Text Moderation. | System error. Contact technical support. |
| ModelArts.5005 | 500 | Failed to access ModelArts. | System error. Contact technical support. |
| ModelArts.5006 | 500 | Failed to access the managed services in AI Gallery. | System error. Contact technical support. |
| ModelArts.5007 | 500 | Failed to access the manager services in AI Gallery. | System error. Contact technical support. |
| ModelArts.5008 | 500 | Failed to access SMN. | System error. Contact technical support. |
| ModelArts.5009 | 500 | Database operation error. | System error. Contact technical support. |
| ModelArts.5010 | 500 | Failed to access OBS. | System error. Contact technical support. |
| ModelArts.5019 | 500 | Failed to access CBC. | System error. Contact technical support. |
| ModelArts.5021 | 500 | Failed to access LCS. | System error. Contact technical support. |
| ModelArts.5039 | 500 | Excessive requests. | Try again later. |
| ModelArts.5050 | 500 | Failed to access HiLens. | System error. Contact technical support. |
| ModelArts.5100 | 500 | The import path illegal. | Please select another object. |
| ModelArts.5101 | 500 | The item version already exists. | Select another version. |
| ModelArts.5300 | 500 | Failed to traverse user source addresses. | System error. Contact technical support. |
| ModelArts.5301 | 500 | Failed to download the source file from OBS. | System error. Contact technical support. |
| ModelArts.5302 | 500 | Failed to upload the source file to the destination address. | System error. Contact technical support. |
| ModelArts.5308 | 500 | Failed to access VAS. | System error. Contact technical support. |
| ModelArts.5311 | 500 | No market category ID found. | System error. Contact technical support. |
| ModelArts.5401 | 500 | Fail to Crypt. | Please re-encrypt or decrypt. |
| ModelArts.6102 | 500 | Internal error. | System error. Contact technical support. |
| ModelArts.6200 | 500 | Internal error. | System error. Contact technical support. |
| ModelArts.6691 | 500 | The algorithm service is abnormal. | System error. Check the service state. |
| ModelArts.6692 | 500 | The dataset service is abnormal. | System error. Check the service state. |
| ModelArts.6699 | 500 | Network error. | Check network connectivity. |
| ModelArts.7001 | 500 | An unknown error occurs in the workspace. | System error. Contact technical support. |
| ModelArts.7008 | 500 | The workspace is abnormal. Only the read-only operation is supported. | System error. Contact technical support. |
| ModelArts.7009 | 500 | The workspace is abnormal. | System error. Contact technical support. |
| ModelArts.7100 | 500 | EPS request error. | System error. Contact technical support. |
| ModelArts.7101 | 500 | PDP request error. | System error. Contact technical support. |
| ModelArts.4383 | 501 | The operation cannot be performed in the dataset. | Check whether the dataset supports the current operation. |
| ModelArts.4385 | 501 | Failed to start the deploy task because an auto deploy task is being executed in the dataset. | Start a new deploy task after the current task is complete. |
| ModelArts.4386 | 501 | Failed to start the auto labeling task because an auto labeling task is being executed in the dataset. | Start a new auto labeling task after the current task is complete. |
| ModelArts.4387 | 501 | Failed to start the pre-labeling task because a pre-labeling task is being executed in the dataset. | Start a new pre-labeling task after the current task is complete. |
| ModelArts.4394 | 501 | Failed to obtain the migration result because a migration task is being executed in the dataset. | Wait until the migration task is complete. |
| ModelArts.4302 | 503 | The backend service is unavailable. | Internal error. Contact technical support. |
| ModelArts.4700 | 503 | The gateway is being stopped. | The platform is being upgraded. Try again later. |
| ModelArts.4503 | 504 | The response from the backend service timed out. | Ensure the service to be accessed is running properly. |
| ModelArts.50004000 | 400 | The request is invalid. | Rectify the fault based on the error information or contact technical support. |
| ModelArts.50004100 | 400 | Content-Type in the request header is invalid. | Use the content type specified in API Reference. |
| ModelArts.50005102 | 400 | The quota is insufficient. | Contact technical support to increase the quota. |
| ModelArts.50005103 | 400 | No activated ModelArts licenses found. | Contact technical support to increase the quota. |
| ModelArts.50005104 | 400 | The license has expired. | Contact technical support to renew the license. |
| ModelArts.50015028 | 400 | Failed to create or update the warm-up task because it did not meet the validation rules | Possible causes are as follows:
1 Failed to create the warmup task because the subpool is not bound to any nodes.
2 Failed to create the warmup task because there is a logical subpool.
3 Failed to create the warmup task because the number of target warmup nodes exceeds the available nodes in the resource pool.
4 Failed to create the warmup task because the number of warmup tasks has reached the upper limit.
5 Failed to create the warmup task because there is a duplicate model path address in the resource pool.
6 Failed to modify the warmup task because the number of target warmup nodes cannot be zero.
7 Failed to create the warmup task because the name does not meet the validation rules.
8 Failed to create the warmup task because the remaining resources in the resource pool are insufficient.

Please troubleshoot and resolve the issue based on the above possible causes. For more details, refer to the troubleshooting guide: How to Handle warmup Failures, or contact technical support. |
| Modelarts.50015029 | 400 | Node binding disable failed due to an active weight warm-up task in the sub-pool | Before disable node binding, ensure that there are no model warmup tasks in the subpool. |
| Modelarts.50015030 | 400 | Node rebinding failed because the sub-pool has an active weight warm-up task. Node draining must be enabled to proceed | When there are warmup tasks in the subpool, please enable node draining when rebinding nodes. |
| ModelArts.50020100 | 400 | Failed to create or update the task due to insufficient available resources in the resource pool. | You can ensure that the resource pool meets the resource requirements for warmupTask  by releasing unused jobs. |
| ModelArts.50020200 | 400 | Fail to create NCCLTest job | Ensure that no other NCCLTest job is running in the cluster. |
| ModelArts.50020201 | 400 | The value of MaxBytes in the job configuration must be greater than the value of MinBytes | Ensure the value of MaxBytes in the job configuration greater than the value of MinBytes |
| ModelArts.50020202 | 400 | MaxBytes or MinBytes in job configuration is invalid | The values of MaxBytes and MinBytes must be integers starting with 1 to 1024 and ending with B,K,M,G,T,KB,MB,GB,TB |
| ModelArts.50020203 | 400 | The bucket in job configuration does not exist. | Ensure the bucket is available. |
| ModelArts.50020204 | 400 | Some nodes are unavailable, or flavors of nodes are inconsistent. | Ensure that the nodes are available and have the same flavors . |
| ModelArts.50020205 | 400 | Nodes flavors are not GPU | Ensure that the selected nodes flavors are GPU |
| ModelArts.50001000 | 401 | Failed to authorize the access request. | Rectify the fault based on the error information or contact technical support. |
| ModelArts.50002000 | 403 | The access is prohibited. | Rectify the fault based on the error information or contact technical support. |
| ModelArts.50015012 | 403 | The pool has logical pools. | Ensure the logical pools have beed deleted. |
| ModelArts.50005101 | 404 | Failed to obtain the resource. | Ensure the resource is available and the name is correct. |
| ModelArts.50015001 | 404 | Failed to obtain the resource pool. | Ensure the resource pool is available and the name is correct. |
| ModelArts.50025001 | 404 | Failed to obtain the network. | Ensure the network is available and the name is correct. |
| ModelArts.50005100 | 409 | The name of the resource already exists. | Delete the resource with the same name or use another name, and try again. |
| ModelArts.50015000 | 409 | The name of the resource pool already exists. | Delete the resource pool with the same name or use another name, and try again. |
| ModelArts.50015002 | 409 | You have pending orders for the resource pool. | Handle the pending orders before creating a new one. |
| ModelArts.50025000 | 409 | The name of the network already exists. | Delete the network with the same name or use another name, and try again. |
| ModelArts.50004400 | 413 | The request body is oversized. | Rectify the fault based on the error information or contact technical support. |
| ModelArts.50005000 | 500 | An internal error occurred. | Rectify the fault based on the error information or contact technical support. |
| ModelArts.8000 | 400 | Cannot find infer service manager by type {0}. | Please check the inference service type; currently, only REAL_TIME is supported. |
| ModelArts.8001 | 400 | The env key is invalid, it can only contain 64 letters, digits, or underscore (_), and must start with letters or underscore. | Please verify the validity of the environment variable key-value pairs. |
| ModelArts.8002 | 400 | Invalid input: The env value cannot include HTML tags like <, ^, or >. | Please verify the validity of the environment variable key-value pairs. |
| ModelArts.8003 | 400 | Cannot find a specific flavor. | Please check if there are available specifications. |
| ModelArts.8004 | 400 | Invalid image source {0} | Please modify the image source. |
| ModelArts.8006 | 409 | Service name {0} must be unique. | Please enter the service name is unique. |
| ModelArts.8007 | 400 | The single-machine deployment type has only one instance unit. | Please ensure there is only one instance unit. |
| ModelArts.8009 | 400 | The scheduler, manager, worker units of the MindIE framework need one for each. | Please ensure there is one Mindie framework scheduling unit, one management unit, and one work unit. |
| ModelArts.8010 | 400 | The scheduler, prefill, decode units of the VLLM framework need one for each. | Please ensure there is one VLLM framework scheduling unit, one full inference unit, and one incremental inference unit. |
| ModelArts.8011 | 400 | The current deployment type {0} supports only the Mindie and VLLM frameworks. | Please ensure the deployment type is Mindie and VLLM framework. |
| ModelArts.8012 | 400 | The number of instance units in dist must be three. | Please check that the total number of instance units is three. |
| ModelArts.8013 | 400 | Invalid deployment type {0}, please try again. | After switching to the correct deployment type, proceed with redeployment. |
| ModelArts.8014 | 400 | The current deployment type {0} supports only the Common framework. | Parameter validation failed; fill in the corresponding parameters according to the error message. |
| ModelArts.8015 | 400 | The api-key is being used by other services. | Please switch a different API key. |
| ModelArts.8016 | 400 | The api-key already bound to this service. | The current service is already bound to this API key; please use an API key that has not been bound before. |
| ModelArts.8017 | 400 | The number of api-keys exceeds limit. | Please delete the existing API key before creating a new one. |
| ModelArts.8019 | 400 | The API Key for authorizing all online services does not support binding or unbinding individual services. | Re-invoke the service. |
| ModelArts.8020 | 400 | The api-key not bind to this service. | Please enter the API key that is already bound to the current service. |
| ModelArts.8021 | 409 | Conflict api-key name: {0}, api-key name cannot be duplicated. | Input name of api-key which not be duplicated. |
| ModelArts.8023 | 400 | Cannot find dispatcher group by service id {0}. | Re-select the service. |
| ModelArts.8024 | 404 | Cannot find service with id {0} and project {1} or you are not authorized to perform operation. | Please check whether you have the corresponding permissions |
| ModelArts.8025 | 400 | The total weight of the service instance group must be 100. The current total weight is {0}. | Parameter validation failed, please fill in the corresponding parameters according to the error prompt. |
| ModelArts.8026 | 400 | The names of service instance groups must be unique. | Please ensure that the instance group name is unique. |
| ModelArts.8027 | 400 | The sfs turbo {0} is not available. | Please check if the SFS Turbo network association is available. |
| ModelArts.8028 | 400 | Only [hpc] type sfs turbo is supported. | Check if the Turbo specification is correct. |
| ModelArts.8029 | 400 | The system encountered an error when calling the ModelArts resource management service.{0} | Contact service operation personnel for resolution. |
| ModelArts.8030 | 400 | The number of service: {0} versions has reached the upper limit: {1}. Delete the versions and try again. | The maximum number of versions exceeds the limit, you need to delete the number of versions to below the prompted number according to the prompt. |
| ModelArts.8031 | 400 | The current online service {0} already has version {1}. You can select an existing version to modify only the description. | The target version number for the current upgrade already exists, you need to select an unused version number; or check the request body, if you need to modify a service with an existing version number, you can only modify the description field. |
| ModelArts.8032 | 400 | The corresponding service upgrade type cannot be found based on the request body data. Check whether the request body is correct based on the API document. | Unable to find the corresponding service builder based on the request body data, you need to check if the update request body is correct. |
| ModelArts.8033 | 400 | The instance group builder cannot be found based on the request body data. Check whether the group_configs parameter in the request body is correct. | Unable to find the corresponding instance group builder based on the request body data, you need to check if the request body is correct. |
| ModelArts.8034 | 400 | System specifications and custom specifications cannot be set at the same time. | System specifications and custom specifications cannot be set at the same time, you need to check if the flavor field and custom_spec field in the request exist simultaneously. |
| ModelArts.8035 | 400 | Protocol of WS/WSS and RateLimit could not exist at the same time. | WS, WSS protocols and ratelimit cannot coexist. |
| ModelArts.8036 | 400 | Unit in RateLimit only support seconds and minutes. | Unit in RateLimit only support seconds and minutes. |
| ModelArts.8037 | 400 | RateLimit must not be null. | Non-WS/WSS protocols must set rateLimit. |
| ModelArts.8039 | 400 | Log type is file, but no file paths specified. | Please check the file path parameter. |
| ModelArts.8040 | 400 | Unsupported upgrade parameter type {0}. | Please enter the parameter types supported by the service. |
| ModelArts.8041 | 400 | Create lts stream failed by quota exceeded. | Please increase the quota or delete unused log streams, then retry. |
| ModelArts.8042 | 400 | Cannot find log group {0}. | Please ensure the log group exists. |
| ModelArts.8043 | 400 | Cannot find log stream {0}. | Please ensure the log stream exists. |
| ModelArts.8044 | 400 | Create lts group failed by quota exceeded. | Please increase the quota and try again. |
| ModelArts.8045 | 400 | Cannot create stream in modelarts log group. | Contact service operation personnel for resolution. |
| ModelArts.8046 | 400 | Only one log config can be created for each log type. | Please check the log type; only one of STDOUT or FILE log types can be selected. |
| ModelArts.8047 | 400 | Cannot modified flavor and custom_spec expect create instance group. | Modifying flavor and custom_spec is not allowed. |
| ModelArts.8048 | 400 | Failed to create direct channel for pool {0}:{1}. | Contact service operation personnel for resolution. |
| ModelArts.8049 | 400 | Cannot {0} service(s) {1}, because there are concurrent operations on the service(s). | Please try again later. |
| ModelArts.8050 | 400 | The protocol in runtime config of real-time service only support: {0}, current parameter is {1}. | Parameter validation failed; fill in the corresponding parameters according to the error message. |
| ModelArts.8051 | 400 | The protocol in runtime config of real-time service only support: {0}, current parameter is {1}. | Parameter validation failed; fill in the corresponding parameters according to the error message. |
| ModelArts.8052 | 400 | The unit size cannot be greater than {0}. | Please ensure the number of instance units is within {0}. |
| ModelArts.8053 | 400 | When role is SCHEDULER or MANAGER, the unit count must be {0}. | Please modify the number of instances. |
| ModelArts.8054 | 400 | The online service is in the process of rollback and cannot be interrupted. Task ID: {0}, Service ID: {1}. | Contact service operation personnel for resolution. |
| ModelArts.8055 | 400 | The ip only support ipv4 or cidr. | Please check the IP blacklist and whitelist configuration; IP blacklist and whitelist configurations only support IPv4 or CIDR formats. |
| ModelArts.8056 | 400 | The white and black ip list can not coexist. | Please check the blacklist and whitelist policies; only one of the access control policy's blacklist ip_black_list and whitelist ip_white_list can exist at the same time. |
| ModelArts.8058 | 400 | Cannot find pod {0}. | Please enter the correct pod ID. |
| ModelArts.8059 | 400 | No available container exists in the pod {0}. | Please ensure that the pod has available containers. |
| ModelArts.8060 | 403 | iam5 abacAction permission policy missing. | Check if the IAM5 permissions for the user's corresponding action are missing. |
| ModelArts.8061 | 403 | Authorization failed: {0} | Modify the authorization policy and retry.
Add "X-Auth-Token-Provider" to the request header and retry, with the value being the domain token or a project token of the service's provider. |
| ModelArts.8062 | 400 | Please connect the pool {0} with your VPC before using direct channel, submit ticket for more information. | Contact service operation personnel for resolution. |
| ModelArts.8063 | 404 | can not find dispatcher group: {0}. | Please ensure the correct instance group ID is entered. |
| ModelArts.8064 | 400 | can not find intranet connection {0}. | Please ensure that the internal network application already exists. |
| ModelArts.8065 | 400 | invalid intranet connection update action: {0}. | Parameter validation failed; please fill in the corresponding parameters according to the error message. |
| ModelArts.8066 | 403 | user can not access this pool: {0}. | Please check whether you have the corresponding permissions |
| ModelArts.8067 | 400 | An intranet access application for the service has been created under the current subnet. The service ID is: {0}. | Please delete the existing internal network access application first, and then reapply. |
| ModelArts.8069 | 400 | The current service({0}) status({1}) does not support creating intranet connection. | The current service status does not support creating intranet connection. |
| ModelArts.8070 | 403 | The user({0}) is not authorized to operate the intranet connection({1}). | Please check whether you have the corresponding permissions |
| ModelArts.8071 | 400 | invalid intranet connection create params. | Please check whether you have the corresponding permissions |
| ModelArts.8072 | 400 | SubPath {0} is invalid. caused by: {1}. | Contact service operation personnel for resolution. |
| ModelArts.8073 | 400 | Model source {0} local host cache is unsupported. | Check whether the parameters meet the specifications and are correct. |
| ModelArts.8074 | 400 | The shared cluster does not support local host cache | Check if the parameters meet the specifications; the public resource pool does not support mounting acceleration. |
| ModelArts.8075 | 400 | The flavor volume size {0}GB less than 1TB, does not support local host cache | Check if the parameters meet the specifications; disk space is less than 1T, and mounting acceleration is not supported. |
| ModelArts.8076 | 400 | Service {0} cannot found InstanceGroup. | Please ensure that the instance group of the current service exists. |
| ModelArts.8077 | 400 | Cloudshell cannot be enabled for service:{0} in the public pool. | The public pool service does not support cloud shell. |
| ModelArts.8078 | 400 | Multiple units in the same instance group must have the same flavors. | Please ensure that the unit specifications of the same instance group are the same. |
| ModelArts.8079 | 400 | The public pool does not support direct channels. | The public pool does not support dedicated channels; please use a dedicated resource pool. |
| ModelArts.8080 | 400 | The public pool does not support dynamic Routing. | The public pool does not support intelligent routing; please use a dedicated resource pool. |
| ModelArts.8081 | 400 | Multi-instance group cannot cross dedicated pool and public pool. | Do not create multi-instance group services across public and dedicated pools. |
| ModelArts.8082 | 400 | The custom_spec parameter cannot be transferred for the public pool creation service. | Parameter validation failed; fill in the corresponding parameters according to the error message. |
| ModelArts.8083 | 400 | Service in public pool cannot use the EFS model. | Parameter validation failed, please fill in the corresponding parameters according to the error prompt. |
| ModelArts.8084 | 400 | No public pool match the specified flavor:{0}. | Please ensure that the correct specifications are entered. |
| ModelArts.8085 | 400 | Only one KubeInfer instance ({0}) is left, will not delete it. | Deleting the kubeinfer instance is prohibited when only one instance remains. |
| ModelArts.8086 | 400 | Service ID {0} not found. | Please enter the correct service ID. |
| ModelArts.8087 | 400 | The public pool does not support the pool LTS strategy. | Switch the LTS policy to auto_create or default. |
| ModelArts.8088 | 400 | Cannot list nodes of pool {0}. | Please ensure that the correct resource pool ID is entered. |
| ModelArts.8089 | 400 | The public pool does not support Priority scheduling. | The public pool does not support priority, please use a dedicated resource pool. |
| ModelArts.8090 | 400 | The public pool does not support enterprise Image. | The public pool does not support enterprise images, please use a dedicated resource pool. |
| ModelArts.8091 | 400 | Cannot list pools of project {0}. | Please ensure that the correct project ID is entered. |
| ModelArts.8092 | 400 | Insufficient public resource {0} on public pool {1}, request: {2}, remaining: {3}.}. | Please check the quota corresponding to the public resource pool. |
| ModelArts.8093 | 400 | The public pool resource is tight and cannot allocate resources. Please reduce the resource quota for this request. | Insufficient resource balance, release other resources or reduce the resource specifications of this request. |
| ModelArts.8094 | 400 | The public pool does not support node affinity. | The public pool does not support node affinity configuration, please use a dedicated resource pool. |
| ModelArts.8095 | 400 | License verification error. | Contact service operation personnel for resolution. |
| ModelArts.8096 | 400 | The license has expired, contact administrator for more information. | Contact service operation personnel for resolution. |
| ModelArts.8097 | 400 | Invalid secret parameter. {0} | The key parameter is invalid. |
| ModelArts.8098 | 400 | Requesting quota resource is over limit:{0}. | Recheck the quota resources. |
| ModelArts.8099 | 400 | Instance ({0}) of the old version can't be recreated, only delete operation supported. | Do not rebuild old instances; please delete them and create new ones. |
| ModelArts.8100 | 400 | Cannot delete direct channel {0}, because the direct channel status is inactive. | Do not delete exclusive channels that have already been deleted. |
| ModelArts.8101 | 400 | Delete direct channel {0} failed, because delete ingress for cce {1} failed, connect K8sProvider failed. | Please check the status of the resource pool corresponding to the exclusive channel. |
| ModelArts.8102 | 400 | Fail to bind or unbind apikey for workspace IDs are not equal, apikey({0}) workspace id: {1}, service({2}) workspace id: {3}. | Check the workspace and api-key information. |
| ModelArts.8103 | 400 | Failed to create obs secret {0}. | Please try again later or contact the service support team for assistance. |
| ModelArts.8104 | 400 | There's duplicate field:{0} in hpa rules. | Check the extended rule field in the parameters, the value already exists. |
| ModelArts.8105 | 400 | Hpa policy has already existed, can not operate. | Check the parameter data, the policy already exists. |
| ModelArts.8106 | 404 | No operation permission. | Check if the user permissions are appropriate. |
| ModelArts.8107 | 404 | The auto-scaling policy cannot be found. | Verify if there is an auto-scaling policy under the parameter instance group ID. |
| ModelArts.8108 | 400 | Hpa rule can not be empty. | Check if the parameters comply with the specifications, where the rule cannot be empty. |
| ModelArts.8109 | 400 | Hpa rule operate can not be empty or value not exist. | Check if the parameters comply with the specifications, where the operation field in the rule cannot be empty or the value is not ADD, UPDATE, DELETE. |
| ModelArts.8110 | 400 | Hpa rule id can not be empty or value not exist. | Check if the parameters comply with the specifications, where the rule ID cannot be empty or the value does not exist. |
| ModelArts.8112 | 400 | Only can create 1 instance by every service in HCS. | Check if the number of instance parameter instance groups exceeds the limit of 1. |
| ModelArts.8113 | 400 | There is already an intranet access request for this service under the current VPC, intranet connection ID: {0}. | For the same service, only one intranet connection request can be created within the same VPC. Please check if there are any requests currently under review, in progress, or already successfully connected. |
| ModelArts.8114 | 400 | VPC does not match subnet ID. | Please check if there is a corresponding subnet under the VPC. |
| ModelArts.8115 | 400 | Cannot support creating pool type intranet connection. | Please use VPC type internal network access. |
| ModelArts.8116 | 400 | Intranet connection id should not be empty. | Check if the internal network connection ID has a null value. |
| ModelArts.8117 | 400 | Insufficient dedicate resource {0} on dedicate pool {1}, request: {2}, remaining: {3}.}. | Please check the resource balance of the dedicated resource pool. |
| ModelArts.8118 | 400 | Insufficient dedicate pool resources, unable to complete the deployment, please release other resources or reduce the quota. | Please release other resources or reduce the resource quota for this request. |
| ModelArts.8119 | 400 | The logical pool whose parent pool has not enabled node binding does not support node affinity. | Please enable node binding for the parent pool. |
| ModelArts.8120 | 400 | No any valid nodes are provided. | Check the provided affinity node list; during validation, nodes that are abnormal, unschedulable, or have high availability enabled will be removed. Currently, no available nodes remain after removal. |
| ModelArts.8121 | 400 | The scaling rules can be added, modified and deleted only when the service is running, concerning, or stopped. | Check the current service status to see if it is running, in an alert state, or stopped. |
| ModelArts.8122 | 400 | Parameter error. The service_id and group_id do not match. | Check your parameters to see if the current group_id belongs to the service_id. |
| ModelArts.8123 | 400 | Failed to query subnet, insufficient permissions. | Check if the current user has the corresponding permissions. |
| ModelArts.8124 | 400 | Tag num cannot be greater than {0}. | Please ensure the number of labels is within {0}. |
| ModelArts.8125 | 400 | The automatic stop time for a task must be set between 1 minute and 7 days. | Exceeded the time range limit. The time range for automatically stopping tasks needs to be between 1 minute and 7 days. |
| ModelArts.8126 | 400 | You can only enable or disable the scheduled scaling rule. | Only the enablement of scheduled scaling rules can be modified. |
| ModelArts.8127 | 400 | The service status does not support this operation: {0}. | Check the service status. |
| ModelArts.8134 | 400 | The SWR service is busy, please try again later. | The SWR service is busy, please try again later. |
| ModelArts.8149 | 400 | Current service:{0} authType not support bind. auth_type is {1} not API_KEY. | Before binding, check whether the auth_type of the service is API_KEY. |
| ModelArts.8167 | 400 | The service deployment has been canceled, service resources are not ready, and the API KEY cannot be bound. | Start the service. After the service is successfully created and the ConfigMap exists, bind the API key. |
| ModelArts.8168 | 400 | The model source must be unique. | Check whether multiple types of model sources are being transmitted simultaneously, such as enabling both obs and sfs turbo mounts at the same time. |
| ModelArts.8169 | 400 | Model Name and Model Type is required when Maas Gateway is enabled. | Check if the relevant parameters of the model have been filled in |
| ModelArts.8170 | 400 | The request offset must be an integer multiple of limit. |  |
| ModelArts.8171 | 400 | An invalid cron expression exists or the new one is invalid. cron: {0}. |  |
| ModelArts.8172 | 400 | The triggering time {0} of the scaling rule and the triggering time {1} of the existing scaling rule coincide within the next year, with a coincidence time of {2}. |  |
| ModelArts.8173 | 400 | The model source must be unique. |  |
| ModelArts.8174 | 400 | Current deployment status: {0}, priority modification is not allowed in this status. | The priority of deployments in running status, error status, and concerning
status cannot be modified. |
| ModelArts.8177 | 400 | Authentication Mode should be None when Maas Gateway is enabled. | Authentication Mode should be None when Maas Gateway is enabled. |
| ModelArts.8178 | 400 | Public Network Access should be disabled when Maas Gateway is enabled. | Public Network Access should be disabled when Maas Gateway is enabled. |
| ModelArts.8179 | 400 | Resource pool {0} does not exist or the x-infer service is disabled. | Check whether the resource pool exists or whether the x-infer service is enabled. |
| ModelArts.8180 | 400 | The image warm up of {0} is not found, please check whether the image warm up is deleted. | check whether the image warm up is deleted. |
| ModelArts.8181 | 400 | The path of image warm up of {0} is not match, please check it. | Check the path of image warm up. |
| ModelArts.8182 | 400 | VPC id is wrong. | Use a correct VPC ID. |
| ModelArts.8183 | 400 | Cannot set the {0} size {1}, Please check the pool's resource flavor. | Cannot set the {0} size {1}, Please check the pool's resource flavor. |
| ModelArts.8184 | 400 | The mount mode of mount path {0} is read-only, and it is not supported to set other mount paths as subpaths of this path. |  |
| ModelArts.8185 | 400 | The current deployment {0} already has version {1}. For existing versions, only the description can be modified. | The target version number for the current upgrade already exists. You need to select an unused version number; or check the request body. If you need to modify a service with an existing version number, you can only modify the description field. |
| ModelArts.8186 | 400 | Parallel file system PFS does not support mounting of nested subPaths | Please check if there is any nesting between paths in the mount path |
| ModelArts.8187 | 400 | Secret parameters cannot be transferred during upgrade deployment. Use correct parameters for upgrade deployment. | Secret parameters cannot be transferred during upgrade deployment. Use correct parameters for upgrade deployment. |
| ModelArts.8188 | 400 | An incorrect deployment instance is obtained during OBS mounting. | Please contact the administrator to correct the mounting parameter settings. |
| ModelArts.8189 | 400 | The weight configuration for deploying {0} is missing. | The weight configuration for deploying {0} is missing. |
| ModelArts.8190 | 400 | Service auth type is not API_KEY, binding api key operation is forbidden. | Update the service auth type to API_KEY. |
| ModelArts.8191 | 400 | The current deployment is in an intermediate state, and this operation cannot be performed. | The current deployment is in an intermediate state, and this operation cannot be performed. |
| ModelArts.8192 | 400 | Deployment version switch failed. | Deployment version switch failed. |
| ModelArts.8193 | 400 | Service has no deployment, binding api key operation is forbidden. | Greate a deployment for the service. |
| ModelArts.8194 | 400 | A single service supports up to {0} deployments. | A single service supports up to {0} deployments. |
| ModelArts.8195 | 400 | The environment variable "{0}" does not support configuration. | The environment variable "{0}" does not support configuration. |
| ModelArts.8197 | 400 | The metric value is outside the tolerance range | The metric value update to the tolerance range |
| ModelArts.8198 | 400 | The number of instances {0} is not within the range of {1} to {2} specified in the metric rule. | Modify the number of instances or the range of metric hpa rule. |
| ModelArts.8199 | 400 | The range of {0} to {1} specified in the metric rule not include the number of instances {2} of periodic hpa rule. | Modify the number of periodic hpa rule or the range of metric hpa rule. |
| ModelArts.8200 | 100 | The {0} plugin is not installed, The metric HPA rules cannot be created. | The {0} plugin is not installed, The metric HPA rules cannot be created. |
| ModelArts.8201 | 400 | Cannot {0} deployment(s) {1}, because there are concurrent operations on the deployment(s). | Please try again later. |
| ModelArts.8202 | 400 | Failed to obtain a token for the OP account. |  |
| ModelArts.8203 | 400 | No OP account is configured. |  |
| ModelArts.8208 | 400 | No available predictive link. |  |
| ModelArts.8209 | 400 | Insufficient dedicate pool resources of {0}, failed to create hpa task for poolName={1}, please reduce the maxReplicas. | please reduce the maxReplicas. |
| ModelArts.8210 | 400 | Current service has already enabled or is enabling the mirror traffic feature. The service protocol only supports HTTP or HTTPS. To enable dedicated channel, you must also enable public network access. | When enabling mirrored traffic, change the service protocol to HTTP or HTTPS, and open a dedicated channel while ensuring public network access is enabled. |
| ModelArts.8211 | 400 | Each service requires at least one deployment to receive normal traffic. | Ensure that at least one deployment of the current service has the mirror_traffic_enable property that is not rue. |
| ModelArts.8212 | 400 | The version has reached the maximum value of 99.99.99. Please delete the existing version |  |
| ModelArts.8213 | 400 | Verify SFS Turbo sub path fail. | Change sub path or retry. |
| ModelArts.8214 | 400 | When the number of GPUs is between 0 and 1, the step must be a multiple of 0.05. |  |
| ModelArts.8215 | 400 | When the number of GPUs is greater than 1, the step must be an integer. |  |
| ModelArts.8216 | 400 | The custom GPU specification cannot be less than 0.05. |  |
| ModelArts.8217 | 400 | This operation will cause only one deployment with mirrored traffic enabled. As a result, the prediction request will fail. Please modify the deployment traffic configuration. | Modify the traffic deployment configuration. |
| ModelArts.8218 | 400 | When image traffic is enabled for deployment {0}, the image traffic value must be set between {1} and {2}. |  |
| ModelArts.8219 | 400 | The unit config only support the same pool resource flavor, please modify. | change the pool resource flavor to same config. |
| ModelArts.8220 | 429 | Request frequency exceeded the throttle threshold. |  |
| ModelArts.8225 | 500 | Failed to access resource pool {0}: {1}. Check whether the resource pool is available. |  |
| ModelArts.8226 | 400 | Log configs must contain STDOUT type. | Configure the log_configs field with the STDOUT type. |
| ModelArts.8229 | 429 | The system is busy. Please try again later. |  |
| ModelArts.8230 | 500 | Unable to find the Public resource pool. |  |
| ModelArts.8232 | 400 | The resource pool plugins do not meet the version requirements for the {0} scheduling policy. Required: operator >= {1} and volcano >= {2}. Please upgrade the pool plugins or use another scheduling policy. | Please upgrade the pool plugins or use another scheduling policy. |
| ModelArts.8233 | 400 | 当前资源规格不支持{0}调度策略，仅 A5 和 A3（非560T）规格支持该调度策略，请选择支持的资源规格或更换调度策略。 | Please select a supported flavor or change the scheduling policy |
| ModelArts.8800 | 404 | Service not found | Service not found |
| ModelArts.8801 | 500 | Service config not found, please retry later. | Service config not found, please retry later. |
| ModelArts.8803 | 500 | The request failed,Contact technical support. | The request failed,Contact technical support. |
| ModelArts.8804 | 403 | direct channel is not enabled | direct channel is not enabled |
| ModelArts.8900 | 401 | Unsupported authentication | Use the correct authentication type. |
| ModelArts.8901 | 401 | Invalid api key | Use the correct API key. |
| ModelArts.8902 | 401 | Api key auth failed | 1. Verify that the API key is bound to the current service;
2. Verify that the API key has not expired. |
| ModelArts.8903 | 503 | Service backend is not available, please retry later. | Service backend is not available, please retry later. |
| ModelArts.8904 | 404 | Service not found | Check if the service exists |
| ModelArts.8905 | 500 | Service config not found, please retry later. | Service config not found, please retry later. |
| ModelArts.8906 | 500 | Service instance groups not found, please retry later. | Service instance groups not found, please retry later. |
| ModelArts.8907 | 500 | Get service config failed, please retry later. | Get service config failed, please retry later. |
| ModelArts.8908 | 500 | Get service instance groups failed, please retry later. | Get service instance groups failed, please retry later. |
| ModelArts.8909 | 500 | The request failed,Contact technical support. | The request failed,Contact technical support. |
| ModelArts.8910 | 400 | Request protocol does not match the service protocol. | Use the correct protocol to initiate the request. |
| ModelArts.8913 | 429 | Service is fused | Service is fused,please retry later. |
| ModelArts.8914 | 403 | Permission deny | Permission deny,please retry later. |
| ModelArts.8915 | 400 | Service id is invalid. | Check the service ID. |
| ModelArts.8916 | 429 | Request connect numbers is over system limit. | Request connect numbers is over system limit,please retry later. |
| ModelArts.8917 | 400 | websocket upgrade error | websocket upgrade error,please retry later. |
| ModelArts.8918 | 400 | Unavailable now, please reconnect later | Unavailable now, please reconnect later |
| ModelArts.8919 | 403 | The source IP address is not allowed to access the service through the intranet. | The source IP address is not allowed to access the service through the intranet. |
| ModelArts.8920 | 403 | The service cannot be accessed through the public network. | The service cannot be accessed through the public network. |
| ModelArts.8921 | 403 | unsupported access type | unsupported access type |
| ModelArts.8922 | 400 | Invalid x-conversation-id because the length exceeds the maximum length allowed. | Invalid x-conversation-id because the length exceeds the maximum length allowed. |
| ModelArts.8923 | 500 | plugin error | plugin error |
| ModelArts.8924 | 400 | Request body JSON format error. | Check the request body JSON format. |
| ModelArts.8925 | 400 | Parameter '%v' is invalid. | Check parameter format or value range. |
| ModelArts.8926 | 400 | Request body JSON format error | Request body JSON format error |
| ModelArts.8926 | 403 | Unsupported operation: %v. | Confirm if the operation is allowed. |
| ModelArts.8927 | 500 | Internal error occurred. | Please retry later or contact support. |
| ModelArts.8928 | 404 | %v not found. | Check resource name or ID. |
| ModelArts.8929 | 403 | service %v quota exceeded %v. | Please upgrade quota or contact admin. |
| ModelArts.8196 | 400 | Up to 10 scaling rules can be added. | Reduce the number of added rules or delete existing rules. |
| ModelArts.2002 | 400 | output_model parameter must be configured for asset publishing. | Please configure the output_model parameter. |
| ModelArts.6927 | 400 | The format of mount path {0} is invalid. The mount path consists of "/[a-zA-Z0-9_-]". | Invalid parameter. Handle the parameter according to the error information. |
| ModelArts.2968 | 500 | ModelArts Studio service exception : %s. | The ModelArts Studio service call is abnormal. Please contact technical support with the error information. |
| ModelArts.2924 | 400 | the access of user swr is exception | Please check the user agency authorization is enough |
| ModelArts.2969 | 400 | Invalid command options for obsfs mount. error : %s | Please check command options for obsfs mount. |
| ModelArts.2925 | 400 | The network between the sfsTurbo storage and resource pool(id :%s)is abnormal. please check it | Please check whether the resource pool uses the ENI network to associate sfsturbo. |
| ModelArts.2966 | 422 | The environment variable (%s) is system-defined and cannot be modified | Please remove the corresponding environment variables |
| ModelArts.2922 | 429 | %s Service Rate Limiting | Please try again later, or contact the relevant personnel to raise the threshold. |
| ModelArts.2923 | 400 | Your account may have insufficient balance to pay the deposit. | Please check whether there are sufficient funds in your account or wait a few minutes and try again. |
| ModelArts.2967 | 422 | The startup command contains abnormal characters | Please check the startup command and make sure it does not contain 4-byte characters. |
| ModelArts.2920 | 400 | The job does not support enabling both mindstudio-insight and tensorboard features simultaneously. | Please modify the job's annotations configuration to enable at most one of them. |
| ModelArts.2921 | 400 | Job is not allowed to set preemptible | Delete the preemptible field in the request |
| ModelArts.2919 | 400 | The non-billing condition is not met due to the failure of dual-token authentication. | Check the request parameter. |
| ModelArts.2917 | 403 | The Current job status is not allowed to modify notification | Please ensure that the current status of job value is within the modify range. |
| ModelArts.2918 | 400 | Affinity type (%s) of the job does not match it (%s) supported by the resource pool. | Modify the affinity type of the job or select another resource pool. |
| ModelArts.2915 | 400 | Exceeded the maximum number (%d) of training experiments. | Delete unnecessary training experiments and try again. |
| ModelArts.2916 | 400 | Exceed quota limit of training job. | Please delete historical jobs or apply for an expanded quota. |
| ModelArts.6713 | 400 | Cannot perform the {0} action, due to {1}. | Please try again later. |
| ModelArts.6715 | 400 | Cannot find agency record for project and user. | Try again after adding user agency. |
| ModelArts.6917 | 400 | {0} path {1} does not exist or user does not have permission to access it. | Please check the storage address. |
| ModelArts.2913 | 400 | The accelerator does not support being used in single-card training. | Select a non-single-card flavor. |
| ModelArts.2914 | 400 | The affinity group size (%s) is greater than the pool HyperinstanceTypeSize (%s). | Check the affinity group size. The value must be an integer not greater than the value of HyperinstanceTypeSize in the pool, or leave the affinity group level empty. |
| ModelArts.2911 | 400 | NFS file system mount error : %s. | Please check whether the NFS file system mount configuration is correct |
| ModelArts.2912 | 400 | Invalid affinity group size : %s. | Check the affinity group size. The value must be a positive integer ranging from 1 to the node count value. |
| ModelArts.50001002 | 403 | Policy doesn't allow {action} to be performed. {message}
 | Ensure that the current user has the required permissions for the operation, or contact the administrator to assign the corresponding permissions.
 |
| ModelArts.50001001 | 403 | Agency lacks required permissions. {message}
 | Ensure that the service agency for the current user has the required permissions for the operation, or contact the administrator to reconfigure the agency.
 |
| ModelArts.2910 | 400 | Model security parameter error | Check the validity of the information in the request. |
| ModelArts.2908 | 400 | Failed to delete secret key (%s), error details : %s | Please check if the secret key name is correct or contact the relevant service for processing |
| ModelArts.2909 | 400 | This pool (%s) does not support this scheduling method | Please use another scheduling method to submit the job. |
| ModelArts.2906 | 400 | Exceeded the upper limit of created paths. | Check whether the current account has created too many paths. Please delete useless paths. |
| ModelArts.2907 | 404 | Failed to find secret key (%s), error details : %s | Please check if the secret key name is correct. |
| ModelArts.8057 | 403 |  | Please navigate to Identity and Access Management and ModelArts Permission Management for configuration. |
| ModelArts.2904 | 404 | path ID (%s) not found. | Check whether the path id is valid. |
| ModelArts.2948 | 400 | Get federated pool (%s) failed : %s. | Please check the validity of the federated pool in the request. |
| ModelArts.2905 | 400 | Duplicate path (path %s). | Change path. |
| ModelArts.2949 | 400 | Job creation failed : %s. | Please check the validity of the parameters in the request. |
| ModelArts.2902 | 400 | Pacific file system mount error : %s. | Please check whether the PACIFIC file system mount configuration is correct |
| ModelArts.2903 | 400 | Banned from federal activities(%s). Reason : %s | Please check the status of current federal jobs. |
| ModelArts.2947 | 413 | The request body is too long. Maximum limit : %s. | Please reduce the request body size. |
| ModelArts.2900 | 404 | Knowledge not found | Check whether knowledge base data files exist in the OPS bucket. |
| ModelArts.2901 | 403 | The flavor (%s) does not support the user group that the current user belongs to. | Please check the user groups to which the current user belongs and the user groups currently supported by the pool |
| ModelArts.6500 | 500 | An internal error occurred. Please try again later or contact the service administrator for assistance. | Please try again later or contact the service support team for assistance. |
| ModelArts.2942 | 400 | The configuration does not support hccl op retry. | Check whether the job configuration supports hccl op retry. |
| ModelArts.2943 | 400 | Invalid request body field '%s' : %s. | Please check if the value and type of this field meet the API requirements. |
| ModelArts.2940 | 400 | The query range exceeds the maximum allowed range (%d) %d. | Please enter a valid time range. |
| ModelArts.2941 | 400 | The page query limit exceeds the maximum allowed (%d). | Please enter a valid limit. |
| ModelArts.2939 | 400 | Start time after than end time. | Please enter valid time params. |
| ModelArts.2937 | 400 | The current flavor (%s) is no longer available for sale | Please use other flavor on sale to create training jobs. |
| ModelArts.2938 | 400 | The timestamp parse failed. | Timestamps may contain non-numeric characters or be excessively long, please enter a valid time format. |
| ModelArts.6978 | 400 | The project_id in the URL does not match the project_id in the token. | Invalid parameter. Handle the parameter according to the error information. |
| ModelArts.2895 | 400 | The user ID is incorrect or does not belong to the current tenant. | Please check the validity of the user ID or whether it belongs to the current tenant. |
| ModelArts.2892 | 400 | The configurable quota list %s does not include the quota %s. | Please configure the supported quotas |
| ModelArts.2893 | 400 | Invalid parameter(the running user id must be an integer within 0-65535) | Modify the running user id to an integer within 0-65535, the default value is 1000 |
| ModelArts.2935 | 403 | Custom flavor only support the use of regular policy. | Please cancel the use of custom flavor or use regular policy. |
| ModelArts.2936 | 400 | Unable to obtain failure diagnosis from job that has not failed or terminated. | Please obtain a failure diagnosis on the failed or terminated training job. |
| ModelArts.2933 | 403 | The resource pool does not allow the current business | Please use the resource pool according to the businesses allowed by the resource pool |
| ModelArts.6410 | 400 | The number of running SSH jobs (including notebook and debugging training jobs) in the dedicated pool has reached the upper limit. | There are no idle ports. Stop or delete SSH jobs that are no longer used to release ports. |
| ModelArts.6850 | 400 | The resource's current state does not permit this operation | 1. Check the current state of the resource
2. Wait until the resource enters an operable state
3. If the state is stuck abnormally, contact operations support |
| ModelArts.6411 | 400 | The number of SSH connections of the current resource specification has reached the upper limit. Change the specification or disable SSH remote development and try again. | The number of SSH connections of the current resource specification has reached the upper limit. Change the specification or disable SSH remote development and try again. |
| ModelArts.2934 | 403 | No permission to operate training job (id : %s) | Check whether you are authorized to perform operations on current training job. |
| ModelArts.2975 | 422 | The currently selected preset image is not available : %s | Please switch to the appropriate preset image. |
| ModelArts.2898 | 400 | Inconsistent workspaceID. | Only jobs in the same workspace can be operated at the same time. |
| ModelArts.2931 | 400 | Invalid environment variable (%s), reason (%s). | Check the validity of the environment variables of the training job. |
| ModelArts.2932 | 400 | The query range exceeds the maximum allowed range (%d) day. | Please enter a valid time range. |
| ModelArts.2899 | 400 | Verify knowledge parameter failed, reason(%s). | Check whether the format of the imported data is correct. |
| ModelArts.2976 | 400 | Job replica count should not exceed pool step size within NoRoCE pool. | Please check the job replica count and pool step size. |
| ModelArts.2896 | 400 | Token type is not support(%s) | Please check the encryption type of the token currently used, and use the supported token according to the error message |
| ModelArts.2930 | 403 | The resource pool been selected has logical subpools and does not support creating training job | You can select a different pool, or delete the logical subpool under the selected pool. |
| ModelArts.2897 | 400 | The number(%d) of jobs exceeds the limit(%d). | Reduce the number of jobs requested. |
| ModelArts.2928 | 403 | Not allow to start two SCC encryption switching tasks at the same time | You can view the existing SCC encryption switching tasks, or wait for the current SCC encryption switching task to finish. |
| ModelArts.2929 | 404 | Training job (ID : %s) not found. | Check whether the training job information in the request is valid. |
| ModelArts.2926 | 403 | Public flavor is not allowed to set preemptible. | Delete the preemptible field in the request. |
| ModelArts.2927 | 400 | Node affinity is not supported when node binding is not enabled in the logical sub-pool. | Please enable node binding or switch to another resource pool. |
| ModelArts.70512011 | 404 | Asset not exist | Please check the asset is existed and try again. |
| ModelArts.70512012 | 400 | Invalid asset configuration. | Please check whether the file names or file contents in the asset catalog comply with the asset specifications. |
| ModelArts.70512059 | 400 | asset already exist | Please check the asset is existed and try again. |
| ModelArts.70512060 | 400 | Permission denied, please only operate assets you have created yourself. | Please only operate assets you have created yourself. |
| ModelArts.70512061 | 400 | Asset version not incrementing sequentially. | Ensure the new asset version number follows the correct sequence. |
| ModelArts.70512062 | 400 | Parent asset ID is error. | Ensure the parent asset id is correct. |
| ModelArts.70512063 | 400 | Asset is in use and cannot be deleted. | Ensure that the assets are not associated with any tasks. |
| ModelArts.70512064 | 400 | Main version not exist, failed to publish the existing group. | Ensure that the asset group version exist. |
| ModelArts.70512065 | 400 | Asset owner is error. | Ensure the asset owner is correct. |
| ModelArts.70512066 | 400 | Op container not allowed to publish asset. | Op container not allowed to publish asset. |
| ModelArts.70512067 | 400 | The backup bucket cannot be deleted because it contains model weight files. | Clear the data in the backup bucket before deleting it. |
| ModelArts.70512068 | 404 | The backup bucket does not exist. | Manually create the backup bucket first. |
| ModelArts.70512069 | 400 | Backup role not exist. | Check if backup role exist. |
| ModelArts.70512070 | 400 | Failed to request OMS service. | Failed to request OMS service. |
| ModelArts.70512071 | 404 | Failed to obtain the asset tag information. | Checking whether the file exists or permission configuration is correct：{0}. |
| ModelArts.70512072 | 403 | Failed to check permission in workspace. | Please check the fine-grained policy configuration for IAM services. Checking whether obtain the {0} permissions |
| ModelArts.70512073 | 403 | Failed to check permission in IAM5. | Please check the fine-grained policy configuration for IAM services. Checking whether obtain the {0} permissions. |
| ModelArts.70512074 | 400 | Failed to parse the parameter. | Check if the parameters {0} are correct. |
| ModelArts.70512075 | 400 | The asset has created rule. | Check existing rule. |
| ModelArts.70512076 | 404 | Duplicate backup bucket name. | The backup bucket name already exists. Update the bucket name and try again. |
| ModelArts.70512077 | 400 | Asset type is null. | Add asset type in request param. |
| ModelArts.70512078 | 400 | Failed to get temporary download path. | Check whether the asset path or permission configuration is correct：{0}. |
| ModelArts.70512079 | 400 | Failed to query file list. | Check whether the asset path or permission configuration is correct：{0}. |
| ModelArts.70512080 | 400 | Duplicate dataset name, please change the dataset name. | Change the dataset name and try again. |
| ModelArts.70512081 | 400 | Duplicate asset_code + asset_version. | Check if asset info exists. |
| ModelArts.70512082 | 403 | Only available for operation accounts. | Use operation accounts. |
| ModelArts.70512083 | 400 | Preset assets cannot be updated or deleted. | Please do not attempt to update or delete preset assets. |
| ModelArts.70512084 | 400 | Dataset operator validation failed: {0}. | Check if the operator configuration is correct. {0} |
| ModelArts.70512085 | 400 | Failed to delete asset files. | Check if the asset location is correct. |
| ModelArts.70512086 | 403 | Query assets list failed. | Please check the IAM service fine-grained policy configuration. |
| ModelArts.70512087 | 403 | Create asset failed. | Please check the IAM service fine-grained policy configuration. |
| ModelArts.70512088 | 403 | Query asset detail failed. | Please check the IAM service fine-grained policy configuration. |
| ModelArts.70512089 | 403 | Update asset detail failed. | Please check the IAM service fine-grained policy configuration. |
| ModelArts.70512089 | 403 | Delete asset detail failed. | Please check the IAM service fine-grained policy configuration. |
| ModelArts.70512090 | 403 | Query asset resource failed. | Please check the IAM service fine-grained policy configuration. |
| ModelArts.70512091 | 403 | Query asset extend message failed. | Please check the IAM service fine-grained policy configuration. |
| ModelArts.70512092 | 403 | Query asset detail failed. | Please check the IAM service fine-grained policy configuration. |
| ModelArts.70512093 | 403 | Query asset tags failed. | Please check the IAM service fine-grained policy configuration. |
| ModelArts.70512094 | 403 | Query asset operation records failed. | Please check the IAM service fine-grained policy configuration. |
| ModelArts.70512102 | 403 | Show asset file download path failed. | Please check the IAM service fine-grained policy configuration. |
| ModelArts.70512096 | 403 | Query asset files failed. | Please check the IAM service fine-grained policy configuration. |
| ModelArts.70512098 | 400 | Invalid tag key. | Tag key must be non-empty and unique, 1~128 characters long, can contain letters, digits, spaces and _.:=+-@ characters, no leading or trailing spaces, and must not start with _sys_. |
| ModelArts.70512099 | 400 | Invalid tag value. | Tag value can be empty string, 0~255 characters long, can contain letters, digits, spaces and _.:=+-@ characters, no leading or trailing spaces. |
| ModelArts.70512100 | 404 | Registration record not exist. | Please check the record ID is correct. |
| ModelArts.70512101 | 400 | Registration record status does not allow this operation. | Please check if the record status meets the operation requirements. |

