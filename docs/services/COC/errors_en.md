# COC (COC) Error Codes

This file is the model error code table for all operations of the service COC. The "Common Error Codes" section of each operation document references this file.

| Error Code | HTTP Status | Description | Solution |
| --- | --- | --- | --- |
| COC.00021002 |  | Invalid parameter values. | Check whether the submitted parameters are correct or contact COC O&M personnel. |
| COC.00021214 |  | The compliance report is not exists. | Contact COC O&M personnel. |
| COC.00021213 |  | No permission to operate this compliance report. | You do not have the permission to perform operations on the current compliance report. Contact COC O&M personnel. |
| COC.00021101 |  | The baselineId is blank. | Contact COC O&M personnel. |
| COC.00021102 |  | The patch baseline is not exists. | Contact COC O&M personnel. |
| COC.00021218 |  | Login user is null. | Contact COC O&M personnel. |
| COC.00021104 |  | No permission to operate this patch baseline. | Please input your own patch baseline. |
| COC.00021109 |  | Patch Baseline Filters in the rule is empty. | Contact COC O&M personnel. |
| COC.00110000 |  | Failed to operate account. Login user not sre account. | Switch to the SRE account. |
| COC.00227002 |  | The SLA template does not exist. | Check whether the SLA rule ID can be found. |
| COC.00227006 |  | The template does not belong to this account. | Check whether the SLA rule ID belongs to the current user. |
| COC.00227007 |  | The template type does not match. | Check whether the operation object of the user is correct. |
| COC.00227008 |  | The work order does not exist. | Contact COC O&M personnel. |
| COC.00227028 |  | The SLO is not exist. | Contact COC O&M personnel. |
| COC.00227031 |  | You do not have the permission to operate this sloInfo. | Contact COC O&M personnel. |
| COC.00017027 |  | The current interrupt-records does not belong to you or not exist. You do not have the permission to operate this. | Contact COC O&M personnel. |
| COC.00236003 |  | The current alarm is not exist. | Contact COC O&M personnel. |
| COC.00236011 |  | The current alarm does not belong to you. You do not have the permission to access the alarm. | Contact COC O&M personnel. |
| COC.00015016 |  | The current accountId is not exist. You do not have the permission to sync this domain. | Contact COC O&M personnel. |
| COC.00195008 |  | Failed to obtain IAM data. | Contact COC O&M personnel. |
| COC.00010009 |  | Param can not be empty. | Check whether the parameters are valid. |
| COC.00010014 |  | Call iam with query projects failed. | Contact COC O&M personnel. |
| COC.00015017 |  | The response entity of the remote invoking interface is null. | Contact COC O&M personnel. |
| COC.00010001 |  | Internal server error. | Contact COC O&M personnel. |
| COC.00015005 |  | Project Id is null. | Contact COC O&M personnel. |
| COC.00011013 |  | Login user is null. | Contact COC O&M personnel. |
| COC.00014104 |  | The scheduled task is already disabled. | Contact COC O&M personnel. |
| COC.00017021 |  | Order field or type is wrong. | Contact COC O&M personnel. |
| COC.00014102 |  | The scheduled task is not exists. | Contact COC O&M personnel. |
| COC.00014121 |  | This schedule task not belong to accountId. | Contact COC O&M personnel. |
| COC.00014103 |  | Cancel task schedule failed. | Contact COC O&M personnel. |
| COC.00014110 |  | The scheduled task is already enabled. | Refresh the page. |
| COC.00014131 |  | The scheduled task trigger time parameter is null. | Enter a correct execution time. |
| COC.00014132 |  | The time zone parameter is invalid. | Enter a correct time zone. |
| COC.00014133 |  | The time parameter is a historical time or an invalid time. | Select a task execution time later than the current time. |
| COC.00012003 |  | Get next execute time failed. | Contact COC O&M personnel. |
| COC.00012001 |  | Internal server error. | Contact COC O&M personnel. |
| COC.00014149 |  | There is no time to execute. | Contact COC O&M personnel. |
| COC.00014134 |  | The cron parameter is an invalid cron expression. | Enter a correct cron expression in the six-field format, for example, 0 * * * *? (once every minute). |
| COC.00014135 |  | The periodic scheduled time is an invalid time. | Enter a valid periodic execution time. |
| COC.00014136 |  | The period parameter is invalid. | Enter a valid periodic execution time. |
| COC.00014138 |  | The user is created too much,Please contact the administrator. | The maximum number of scheduled tasks of the user is exceeded. Delete one scheduled task and try again. |
| COC.00014002 |  | Invalid parameter values. | Check whether the submitted parameters are correct or contact COC O&M personnel. |
| COC.00014150 |  | The reviewer name or notification information cannot be empty. | Select or enter the reviewer name and notification information. |
| COC.00014151 |  | The approver notification information is incomplete. | Enter the complete notification information about the reviewer. |
| COC.00014153 |  | Execute personnel failed. | Contact COC O&M personnel. |
| COC.00014172 |  | The reviewer does not exist. | Contact COC O&M personnel. |
| COC.00014143 |  | The resource does not meet the requirements. Check the permission or resource status. | Contact COC O&M personnel. |
| COC.00014142 |  | Failed to obtain CMDB data. | Contact COC O&M personnel. |
| COC.00010002 |  | Invalid parameter values. | Check whether the submitted parameters are correct or contact COC O&M personnel. |
| COC.00014147 |  | The task cannot be deleted when it is enabled. | Change the task status and try again. |
| COC.00014139 |  | The scheduled task is being started and cannot be deleted. | Change the task status and try again. |
| COC.00040600 |  | The script name is duplicated. | Enter another name. |
| COC.00040601 |  | The script name format is invalid. | Enter a script name in a valid format. |
| COC.00040701 |  | Target instance by batch exceed limit. | Enter the number of instances that meet the batch limit. |
| COC.00112334 |  | Assess status error. | Enter the correct assess status. |
| COC.00112330 |  | Assess task id is empty. | Enter the correct assess task id. |
| COC.00112329 |  | Application already exists. | Enter a non-repetitive application. |
| COC.00112328 |  | Application is not found from CMDB. | Check if the application exists in the Application Management. |
| COC.00112333 |  | The number of assess app exceeds the limit. | Use an application that does not exceed the limit for assess. |

