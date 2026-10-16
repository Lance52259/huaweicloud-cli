# CSMS (CSMS) Error Codes

This file is the model error code table for all operations of the service CSMS. The "Common Error Codes" section of each operation document references this file.

| Error Code | HTTP Status | Description | Solution |
| --- | --- | --- | --- |
| CSMS.0002 | 400 | The value of parameter  is invalid. | Enter valid parameters. |
| CSMS.0003 | 400 | the request is invalid. | Enter a valid URL. |
| CSMS.0004 | 400 | The requested body format is wrong. | Enter a valid body |
| CSMS.0005 | 400 | The resource does not exist. | enter a valid secret info |
| CSMS.0103 | 400 | The secret is in the scheduled deletion state. | Ensure that the key is in Enabled or Disabled state. |
| CSMS.0105 | 400 | Can not delete the system internal stage. | Can not delete the system internal stage. |
| CSMS.0106 | 400 | The secret name not found int the db. | Enter the exist secret name in the system |
| CSMS.0107 | 400 | The secret is in schedule delete state. | The secret is in schedule delete state.Enter other secret |
| CSMS.0108 | 400 | The secret is not in schedule delete state. | The secret is not in the schedule delete state.Enter other secret |
| CSMS.0202 | 400 | The number of secret has reached the upper limit. | Delete other secret |
| CSMS.0203 | 400 | The number of stage has reached the upper limit. | Delete other secret |
| CSMS.0204 | 400 | The number of stage is greater than the quota limit. | Delete other secret |
| CSMS.0301 | 400 | Invalid X-Auth-Token. | Ensure the URI in the URL matches that in X-Auth-Token. |
| CSMS.0401 | 400 | Can not get the protected secret value using the provided KMS key. | Please Ensure that the key exists and the in the enabled state |
| CSMS.0109 | 403 | The secret state is not enabled. | Operat the secret after enable it |
| CSMS.0302 | 403 | The user role has no permission to access the interface. | Contact the administrator to grant required permissions. |
| CSMS.0205 | 404 | Version quota not found for secret | Secret has been deleted,please select  other secret for operation |
| CSMS.0206 | 404 | Stage quota not found for secret | Secret has been deleted,please select  other secret for operation |
| CSMS.0207 | 404 | Secret quota not found. | Secret has been deleted,please select  other secret for operation |
| CSMS.0101 | 409 | The secret name already exists. | Enter other valid secret name |
| CSMS.0102 | 409 | The version id already exists. | Enter other valid version id |
| CSMS.0104 | 409 | The stage name already exists. | Enter other valid stage name |
| CSMS.0001 | 500 | An internal error occurred. | Try again later or contact customer service. |
| CSMS.0006 | 500 | AES encrypt secret value occurred an error. | Try again later or contact customer service. |
| CSMS.0201 | 500 | The number of secret has reached the upper limit. | Delete other secret |

