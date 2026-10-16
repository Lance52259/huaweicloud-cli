# OROAS (OROAS) Error Codes

This file is the model error code table for all operations of the service OROAS. The "Common Error Codes" section of each operation document references this file.

| Error Code | HTTP Status | Description | Solution |
| --- | --- | --- | --- |
| OROAS.12030001 | 404 | The service type {0} not found. |  |
| OROAS.12030002 | 404 | The service type {0} not auth. |  |
| OROAS.12030003 | 404 | The app auth record does not exist, id: {0}. |  |
| OROAS.12030004 | 400 | The value concurrency must be not more than the value of max package num. |  |
| OROAS.12010001 | 400 | Create app error: {0}. |  |
| OROAS.12010002 | 400 | Authenticate token failure. |  |
| OROAS.12010003 | 404 | App {0} not found. |  |
| OROAS.12010004 | 400 | Get app detail error: {0}. |  |
| OROAS.12010005 | 400 | The app {0} already authed. |  |
| OROAS.12010006 | 400 | Delete app failure: {0}. |  |
| OROAS.12010007 | 400 | App num exceeds the limit [{0}]. |  |
| OROAS.12010008 | 400 | App [{0}] already exist. |  |
| OROAS.12070001 | 500 | The file {0} not exist or invalid  |  |
| OROAS.12000001 | 500 | System error. no response. Please try again later or contact customer service. |  |
| OROAS.12060001 | 400 | The bucket {0} does not exist, projectId: {1}. |  |
| OROAS.12060002 | 400 | The object {0} does not exist, bucket: {1}, projectId: {2}. |  |
| OROAS.12060003 | 400 | Failed to access OBS,bucket: {0}, object: {1}, projectId: {2}. |  |
| OROAS.12060004 | 400 | Failed to create OBS client, projectId: {0}. |  |
| OROAS.12060005 | 400 | File upload to OBS failed,bucket: {0}, object: {1}, filePath: {2}. |  |
| OROAS.12060006 | 400 | obs mkdir failed, dir: {0} |  |
| OROAS.12060007 | 400 | obs download failed, bucket: {0}, object: {1}, projectId: {2} |  |
| OROAS.12080001 | 500 | The file {0} zip error  |  |
| OROAS.12080002 | 400 | The file {0} unzip error  |  |
| OROAS.12080003 | 400 | here is a directory structure in the compressed file, please provide a .tar.gz file that contains a single model file ,the file name is {0} |  |
| OROAS.12020001 | 400 | The task {0} does not exist. |  |
| OROAS.12020002 | 400 | The task type {0} does not exist. |  |
| OROAS.12020003 | 400 | The task {0} has been finished. |  |
| OROAS.12020004 | 400 | The service type {0} not auth. |  |
| OROAS.12020005 | 400 | The number of concurrent service [{1}] of app [{0}] exceeds the limit [{2}]. |  |
| OROAS.12020006 | 400 | The total number of concurrent connections of service [{0}] exceeds the limit [{1}]. |  |
| OROAS.12020007 | 400 | Insufficient resources. |  |
| OROAS.12020008 | 400 | The task input valid error, {0}. |  |
| OROAS.12050001 | 403 | The user does not have access rights, project id: {0}. |  |
| OROAS.12050002 | 403 | The user unable to add access rights for others, project id: {0}.  |  |
| OROAS.12050003 | 400 | Duplicate project id: {0}. |  |
| OROAS.12050004 | 403 | The user unable to list user acl, project id: {0}.  |  |
| OROAS.12050005 | 403 | The user agency not found,project id: {0}. |  |
| OROAS.12050006 | 403 | The user agency role is not right,project id: {0}. |  |
| OROAS.12050007 | 403 | The iam role name {0} not found,project id: {1}. |  |

