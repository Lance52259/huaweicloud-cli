# IVS (IVS) Error Codes

This file is the model error code table for all operations of the service IVS. The "Common Error Codes" section of each operation document references this file.

| Error Code | HTTP Status | Description | Solution |
| --- | --- | --- | --- |
| IVS.0001 |  | Request parameter meta is null or empty. |  |
| IVS.0002 |  | Request parameter req_data is redundant. |  |
| IVS.0003 |  | Some necessary request parameters in req_data is null. |  |
| IVS.0004 |  | Image base 64 size is more than 4MB or less than 10KB. |  |
| IVS.0005 |  | Video base 64 size is more than 10MB or less than 10KB. |  |
| IVS.0006 |  | The input face image is invalid. |  |
| IVS.0007 |  | Id card image error: %s. Please try another image. |  |
| IVS.0008 |  | live detect error: %s. Please check your input. |  |
| IVS.0009 |  | face detect error: %s. Please check your input. |  |
| IVS.0010 |  | face compare error: %s. Please check your input. |  |
| IVS.0011 |  | The request param has wrong format, the length of %s exceeds %s bytes / The request param has wrong format, error in parsing %s, %s type expected. / The request param has wrong format, %s is null or empty. / The request param has wrong format, verification_name contain invalid characters. / The request param has wrong format, verification_id length must equal 15 or 18. / The request param has wrong format, verification_id is invalid. |  |
| IVS.0012 |  | Lack Header or Header Content-Type is empty. |  |
| IVS.0013 |  | The authentication token is abnormal. |  |
| IVS.0014 |  | The service has been frozen. |  |
| IVS.0015 |  | The subservice has not been subscribed. |  |
| IVS.0101 |  | Service inner error. |  |

