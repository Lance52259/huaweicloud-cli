# DLF (DLF) Error Codes

This file is the model error code table for all operations of the service DLF. The "Common Error Codes" section of each operation document references this file.

| Error Code | HTTP Status | Description | Solution |
| --- | --- | --- | --- |
| DLF.0100 | 400 | The job does not exist. | Check whether the job exists. |
| DLF.0101 | 400 | The job quota has reached the upper limit. | Apply for a job quota. |
| DLF.0102 | 400 | The job name has been used by another job. | Check whether the job is occupied. |
| DLF.0136 | 400 | Only batch jobs support this API. | Check the interface invoking job. |
| DLF.0137 | 400 | The job instance does not exist. | Check whether the job instance exists. |
| DLF.0201 | 400 | Failed to create the script. | Check the script. |
| DLF.0202 | 400 | The script name has been used by another script. | Check whether the script name is occupied. |
| DLF.0203 | 400 | Failed to modify the script. | Check the script. |
| DLF.0802 | 400 | The specified parameter is not configured. | Check the parameters. |
| DLF.0803 | 400 | Invalid OBS path. | Check the OBS path. |
| DLF.0810 | 400 | The system task to be queried does not exist. | Check the system task. |
| DLF.0815 | 400 | Failed to read the OBS file. | Check the OBS file. |
| DLF.1006 | 400 | The node of the job is empty. | Check the node. |
| DLF.1242 | 400 | The OBS bucket does not exist. | Check the OBS bucket. |
| DLF.3004 | 400 | The job name cannot be empty. | Please check the job name. |
| DLF.3018 | 400 | Invalid job name. | Please check the job name. |
| DLF.3025 | 400 | The scheduling parameter of the job is invalid. | Check the scheduling parameters. |
| DLF.3050 | 400 | Invalid job description. | Please check the description of the job. |
| DLF.6201 | 400 | The script does not exist. | Check the script. |
| DLF.6205 | 400 | The script execution instance does not exist. | Check the execution instance of the script. |
| DLF.6241 | 400 | The resource to be queried does not exist. | Check whether the resource exists. |
| DLF.6247 | 400 | The script type is not specified. | Check the script type. |
| DLF.6253 | 400 | The script quota has reached the upper limit. | Apply for a script quota. |
| DLF.6258 | 400 | The directory contains data and cannot be deleted. | Delete the data in the directory first. |
| DLF.6259 | 400 | A resource with the same name already exists in the directory. | Check whether a resource with the same name exists in the directory. |
| DLF.6263 | 400 | Invalid resource type. | Check the resource type. |
| DLF.6264 | 400 | The OBS path where the resource file is stored is invalid. | Check the OBS path. |
| DLF.6265 | 400 | Invalid resource description. | Check the resource description. |
| DLF.6271 | 400 | Each user can create only one DLI connection. | Check the DLI connection. |
| DLF.6309 | 400 | The connection name is already in use by another connection. | Check whether the connection name is used by another connection. |
| DLF.6322 | 400 | The data connection does not exist. | Check the data connection. |
| DLF.6323 | 400 | The connection type cannot be modified. | Check the connection type. |
| DLF.6416 | 400 | The cluster has been occupied by another connection. | Check the cluster. |
| DLF.6418 | 400 | Set either the DWS cluster name or the cluster access address or port number. Both of them cannot be empty. | Check the cluster DWS cluster name, cluster access address, and port number. |
| DLF.6423 | 400 | An exception occurs when the agent is creating a job. | Try again later or check the agent in CDM cluster status. |
| DLF.6888 | 400 | The account permission is invalid. | Check the account permission. |

