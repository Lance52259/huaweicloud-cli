# AOS (AOS) Error Codes

This file is the model error code table for all operations of the service AOS. The "Common Error Codes" section of each operation document references this file.

| Error Code | HTTP Status | Description | Solution |
| --- | --- | --- | --- |
| RF.10010001 |  | Internal Server Error. |  |
| RF.10011001 |  | Missing required parameter(s). |  |
| RF.10011002 |  | Unrecognized parameter(s). |  |
| RF.10011003 |  | Both template_uri and template_body are given, you should only give exactly one parameter from template_uri and template_body. |  |
| RF.10011005 |  | The length of parameter is longer than upper limit. |  |
| RF.10011006 |  | The length of parameter is shorter than lower limit. |  |
| RF.10011008 |  | Parameter contains invalid letter. Should only contains English characters, number or hyphen. |  |
| RF.10011009 |  | Parameter contains invalid letter. It should start with lower case English characters or number, and only contain lower case English characters, number or hyphen. |  |
| RF.10011010 |  | Parameter contains invalid letter. Should start with Chinese or English characters, and only contains Chinese characters, English characters, number, underscore or hyphen. |  |
| RF.10011013 |  | The size of the file obtained from template_uri exceeds the upper limit. |  |
| RF.10011014 |  | The size of the file obtained from vars_uri exceeds the upper limit. |  |
| RF.10011015 |  | Stack ID is not matched with current stack with stack name. |  |
| RF.10011016 |  | Project ID contains invalid letter. Project ID should only contains English characters, number, hyphen. |  |
| RF.10011018 |  | Execution plan ID is not matched with current execution plan with execution plan name. |  |
| RF.10011022 |  | Invalid file extension. Template file should end with .tf, .tf.json, or .zip |  |
| RF.10011025 |  | Invalid file(s) found in zip. A zip file should not contain tfvars files. |  |
| RF.10011026 |  | The size of unzipped files in zip file is bigger than upper limit. |  |
| RF.10011027 |  | Invalid enum value. |  |
| RF.10011028 |  | Composite Validation Error. |  |
| RF.10011029 |  | Parameter contains invalid letter. Should only contains English characters or number. |  |
| RF.10011031 |  | Parameter contains invalid letter. Should only contains English characters, number, hyphen or underscore. |  |
| RF.10011032 |  | Can not find request body. |  |
| RF.10011033 |  | Request body format is invalid json. |  |
| RF.10011034 |  | Invalid vars URI. Vars URI should start with [http|https] and end with [.tfvars]. |  |
| RF.10011035 |  | Invalid template URI. Template URI should start with [http|https] and end with [.tf|.tf.json|.zip]. |  |
| RF.10011036 |  | The value of parameter is not a valid instance of integer. |  |
| RF.10011037 |  | The field value cannot be empty. |  |
| RF.10011038 |  | Invalid parameter value type. |  |
| RF.10011039 |  | VarKey contains invalid letter. VarKey should Starts with an English letter and only contains English characters, number, hyphen or underscore. |  |
| RF.10011041 |  | The count of unzipped files in zip file is bigger than upper limit. |  |
| RF.10011042 |  | The size of template zip is bigger than upper limit. |  |
| RF.10011046 |  | Account parameter should not contain octothorpe (#). |  |
| RF.10011049 |  | Invalid vars uri. |  |
| RF.10011050 |  | Invalid vars uri content. |  |
| RF.10011051 |  | Invalid vars body. |  |
| RF.10011052 |  | Var value is empty. |  |
| RF.10011055 |  | Invalid json array. |  |
| RF.10011056 |  | Both template_uri and template_body are absence, you should give exactly one parameter from template_uri and template_body. |  |
| RF.10011057 |  | Project ID should only contains lower case hexadecimal characters. |  |
| RF.10011065 |  | Found duplicate values in attribute provider_name. |  |
| RF.10011073 |  | Invalid template body. |  |
| RF.10011074 |  | Invalid template. |  |
| RF.10011075 |  | File type is not matched with file content. |  |
| RF.10011083 |  | Invalid zip from template uri: zip contains malformed file(s) that points to a path outside the root directory of the zip file |  |
| RF.10011084 |  | No parameters in the request need to be modified. |  |
| RF.10011085 |  | The encoding format of template content is unsupported, it should be utf-8 encoded. |  |
| RF.10011087 |  | Unrecognized search option parameter. |  |
| RF.10011088 |  | No valid filter method found. |  |
| RF.10011089 |  | The filter value is invalid. |  |
| RF.10011093 |  | Duplicate fields found. |  |
| RF.10011095 |  | Missing required template parameter for price inquiry. |  |
| RF.10011096 |  | Template parameter is invalid for price inquiry. |  |
| RF.10011102 |  | Malformed template zip file found. Failed to read zip file. |  |
| RF.10011120 |  | The encoding format of json template content [utf-8 with BOM] is unsupported, it should be utf-8 encoded. |  |
| RF.10011122 |  | Agency is not supported in iam v5 scene, if you want to use agency, please use iam v3. |  |
| RF.10011123 |  | Parameter contains invalid letter. Should start with English characters or number, and only contains English characters, number or hyphen. |  |
| RF.10011141 |  | The length of vars_body exceeds the upper limit. |  |
| RF.10011151 |  | The length of file path in template zip file exceeds the upper limit. |  |
| RF.10011152 |  | The length of file name in template zip file exceeds the upper limit. |  |
| RF.10011155 |  | The path of file in zip can not start with path separator(/) |  |
| RF.10011156 |  | The value between path separator in zip can not be empty, single dot (.) or double dot (..). |  |
| RF.10011157 |  | No template file (file name ends with .tf or .tf.json) exists at root dir in zip. There should be at least one template file in root dir in zip. |  |
| RF.10011166 |  | Parameter should only contain lower English characters, numbers or hyphens, start and end with lower English characters or numbers. |  |
| RF.10011167 |  | Invalid function_graph_urn format. |  |
| RF.10011188 |  | Invalid file extension. Policy file should end with .rego |  |
| RF.10011197 |  | Duplicate values cannot be assigned to the same query parameter. |  |
| RF.10012001 |  | Authentication failed. |  |
| RF.10012507 |  | Policy doesn't allow action to be performed. |  |
| RF.10012538 |  | The total count of stacks has exceeded the maximum limit. |  |
| RF.10012540 |  | Too many stacks are being created in parallel, please take a rest and try again later. |  |
| RF.10012541 |  | Too many execution plans are being created in parallel, please take a rest and try again later. |  |
| RF.10012542 |  | Execution plan cannot be applied due to invalid stack status. |  |
| RF.10012543 |  | Execution plan cannot be applied due to invalid execution plan status. |  |
| RF.10012544 |  | Stack cannot be deleted due to invalid stack status. |  |
| RF.10012545 |  | Execution plan cannot be applied because stack has been deployed since execution plan generated. Please regenerate the execution plan based on the latest stack. |  |
| RF.10012546 |  | Auto rollback of stack cannot be enabled due to invalid stack status. |  |
| RF.10012547 |  | Invalid stack status. The stack cannot be continue-deployed. |  |
| RF.10012549 |  | Invalid stack status. The execution plan cannot be deleted. |  |
| RF.10012573 |  | Too many stack sets are being created in parallel, please try again later. |  |
| RF.10013001 |  | Stack does not exist. |  |
| RF.10013002 |  | Execution plan does not exist. |  |
| RF.10013023 |  | The stack template does not exist. |  |
| RF.10013029 |  | Product does not exist for price inquiry. |  |
| RF.10013501 |  | Conflict execution plan name. Execution plan with name already exist. |  |
| RF.10013502 |  | Conflict stack name. Stack with name already exist. |  |
| RF.10013503 |  | Stack operation requests conflicted. Another request is being processed. Please retry later. |  |
| RF.10014001 |  | Too many requests. Please try again in a few minutes. |  |

