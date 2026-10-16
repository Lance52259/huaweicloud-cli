# CBS (CBS) Error Codes

This file is the model error code table for all operations of the service CBS. The "Common Error Codes" section of each operation document references this file.

| Error Code | HTTP Status | Description | Solution |
| --- | --- | --- | --- |
| CBS.0000 |  | User does not have public beta permission | Please apply for public beta permission according to the interface prompts. |
| CBS.0011 |  | Authentication failed | Check if the token is correct and try again with the correct token. |
| CBS.0012 |  | Missing authentication information | Complete the correct authentication information and try again. |
| CBS.0013 |  | Authentication information acquisition failed | Check if the token is correct and try again with the correct token. |
| CBS.0021 |  | Request parameter exception | Check the request parameter field name, modify it correctly, and then try again. |
| CBS.0022 |  | Request parameter content error | Check the content of the request parameters, modify them correctly, and then try again. |
| CBS.9999 |  | db error | There is an error in the service backend. It is recommended to submit a work order for processing and have a professional engineer handle the fault for you. |
| CBS.9998 |  | iam error | There is an error in the service backend. It is recommended to submit a work order for processing and have a professional engineer handle the fault for you. |
| CBS.9997 |  | There is a core abnormality inside the lab | There is an error in the service backend. It is recommended to submit a work order for processing and have a professional engineer handle the fault for you. |
| CBS.1114 |  | Service not activated | Follow the interface prompts to activate or purchase services. |
| CBS.1124 |  | Service activation failed | Check if the service activation conditions are met, and then try again. |
| CBS.1134 |  | Request issuance failed | There is an error in the service backend. It is recommended to submit a work order for processing and have a professional engineer handle the fault for you. |
| CBS.0031 |  | Internal service exception | There is an error in the service backend. It is recommended to submit a work order for processing and have a professional engineer handle the fault for you. |
| CBS.0032 |  | ES resource does not exist | There is an error in the service backend. It is recommended to submit a work order for processing and have a professional engineer handle the fault for you. |
| CBS.1214 |  | The dataset resource queried does not exist | Check if the dataset ID is correct and try again with the correct ID. |
| CBS.1611 |  | OBS access failed | Confirm whether the OBS certification information is correct and try again using the correct certification information. |
| CBS.1612 |  | OBS resource does not exist | Confirm the existence of OBS resources and try again. |
| CBS.1613 |  | File format abnormality | Confirm that the file format meets the requirements and try again. |
| CBS.2114 |  | The qabot resource queried does not exist | Check if the qabot ID is correct and try again with the correct ID. |
| CBS.2122 |  | Qabot creation parameter error | Check the qabot parameter and try again with the correct parameters. |
| CBS.2125 |  | The number of robots exceeds the limit | Check if the number of robots created has exceeded 3 and try again. |
| CBS.2145 |  | The knowledge base, dictionary, model and other resources related to lab have not been deleted | Check if the knowledge base, dictionary, model, and other resources in the lab have been deleted, and then try again. |
| CBS.2154 |  | The qabot resource to be restarted does not exist | Check if the qabot ID is correct and try again with the correct ID. |
| CBS.2202 |  | The import parameters of the knowledge base are incorrect | Check the import parameters of the knowledge base and try again with the correct parameters. |
| CBS.2203 |  | The file format of the knowledge base to be imported is abnormal | Check the file format, make the correct modifications, and then try again. |
| CBS.2205 |  | The number of qa pairs to be imported into the knowledge base exceeds the limit | Check if the number of qa pairs to be imported has exceeded 1 million, and then try again. |
| CBS.2611 |  | OBS access failed | Confirm if the account has access to OBS and try again. |
| CBS.2624 |  | Bucket resource does not exist | Confirm if the bucket resource exists and try again. |
| CBS.2641 |  | Path parameter exception in uri | Check the path field name in the uri parameter, modify it correctly, and then try again. |
| CBS.2312 |  | Body parameter error | Check the parameters in the body and try again with the correct parameters |
| CBS.2322 |  | Question and answer request parameter error | Check the parameters in the body and try again with the correct parameters |
| CBS.2334 |  | The question and answer resource to be evaluated does not exist | Check if the request ID is correct and try again with the correct ID. |
| CBS.2344 |  | The question and answer resource to be converted into manual does not exist | Check if the request ID is correct and try again with the correct ID. |
| CBS.2412 |  | Parameter error in the text sequence to be detected | Check the parameters in the body and try again with the correct parameters |
| CBS.2413 |  | Abnormal format of the text sequence to be detected | Check the format of the text sequence, modify it correctly, and then try again |
| CBS.0001 |  | User request parameter error | Please check the request parameters and modify them according to the error prompt. |
| CBS.0003 |  | Unable to find the requested resource | Please check if the requested resource ID is filled in correctly according to the error prompt. |
| CBS.0002 |  | Authentication failed | Check if the token is correct and try again using the correct token. |

