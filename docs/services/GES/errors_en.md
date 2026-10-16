# GES (GES) Error Codes

This file is the model error code table for all operations of the service GES. The "Common Error Codes" section of each operation document references this file.

| Error Code | HTTP Status | Description | Solution |
| --- | --- | --- | --- |
| GES.0001 |  | Incorrect parameter. | 1. Check whether the project ID or graph ID in the URL is correct.; 2. Check whether the request header is correct, for example, whether X-Auth-Token is correct. |
| GES.0016 |  | Resource not found | 1. Check whether the project ID in the URL is the same as the project ID of the token. ; 2. Ensure that the project ID in the URL is the same as that of the graph. |
| GES.7000 |  | The graph does not exist or has been deleted. | 1. Call the graph query API to query all graphs.; 2. Check whether the project ID or graph ID in the URL is correct. |
| GES.7001 |  | The graph is not running. | 1. Call the graph query API to query all graphs.; 2. View the graph list returned in the preceding step and check whether the graph status corresponding to the graph ID in the URL is 200. |
| GES.7002 |  | The graph is being backed up. | 1. Call the graph query API to query all graphs.; 2. View the graph list returned in the preceding step and check whether the graph status corresponding to the graph ID in the URL is 903. |
| GES.7003 |  | The graph is being stopped or is stopped. | 1.  Call the graph query API to query all graphs.; 2. View the graph list returned in the preceding step and check whether the graph status corresponding to the graph ID in the URL is 900 or 901. |
| GES.7004 |  | Components at the IaaS layer are faulty. | Check whether the components at the IaaS layer, such as IAM, VPC, ECS, and OBS, are faulty. |
| GES.7005 |  | The underlying service of the graph engine is unavailable. | Try again later or contact technical personnel. |
| GES.7006 |  | An internal error occurs in the underlying service of the graph engine. | Try again later or contact technical personnel. |
| GES.7007 |  | The job does not exist. | Check whether the job ID in the URL is correct. |
| GES.7008 |  | The job is stopped. | Jobs cannot be stopped repeatedly. |
| GES.7009 |  | The job operation is not supported. | The job operation is not supported. |
| GES.7010 |  | Failed to verify the schema and data files. | Check whether the schema file matches the edge and vertex data files. |
| GES.7011 |  | The path or name of the schema or data file is invalid. | Check whether the name of the scheme, vertex, or edge data file is valid. The name can contain only letters, digits, underscores (_), exclamation marks (!), hyphens (-), dot marks (.), asterisks (*), left brackets, right brackets, and slashes (/). |
| GES.7012 |  | Failed to verify the graph name. | Check the graph name. The name contains 4 to 64 characters, starting with a letter. Only letters, digits, and underscores (_) are supported. |
| GES.7013 |  | The graph name already exists. | 1. Call the graph query API to query all graphs.; 2. Query the graph list returned in the preceding step and check whether the name field in the request body already exists. |
| GES.7014 |  | An error is reported when the metadata verification API is called. | Check whether the value of action_id is check-schema. |
| GES.7015 |  | The graph is not running or is stopped. | 1. Call the graph query API to query all graphs.; 2. View the graph list returned in the preceding step and check whether the graph corresponding to the graph ID in the URL exists or is in the 900 status. |
| GES.7016 |  | The request body or header is invalid. | Check the API reference and ensure that every configuration item in the request body and header is correctly configured. |
| GES.7017 |  | The object does not exist. Check whether the bucket or object name is correct. | Check whether the schema, vertex, and edge data files in the request body exist on OBS. |
| GES.7018 |  | The number of graphs or edges reaches the upper limit. | Call the quota query API to check whether graphs have available quotas. |
| GES.7019 |  | The number of graph backups reaches the upper limit. | Call the quota query API to check whether graph backups have available quotas. |
| GES.7020 |  | The VPC does not exist. | Check whether the VPC ID in the request body exists. |
| GES.7021 |  | The subnet cannot be found in the specified VPC. | Check whether the subnet ID in the request body exists or belongs to the preceding VPC. |
| GES.7022 |  | The security group does not exist. | Check whether the security group ID in the request body exists. |
| GES.7023 |  | The graph size index is invalid. | Check whether the graph size index in the request body is valid. |
| GES.7024 |  | The graph backup does not exist or has been deleted. | 1. Call the backup query API to query all backups of a specified graph.; 2. Check whether the backup ID or graph ID in the URL is correct. |
| GES.7027 |  | Failed to create an agency. | 1. Assign the security administrator role to the user group to which the user belongs. For details, see Dealing with Insufficient Permission for Creating Agencies.; 2. If the fault persists, report the error information in errorMessage to technical personnel. |
| GES.7028 |  | Failed to authorize an agency. | 1. Assign the security administrator role to the user group to which the user belongs. For details, see Dealing with Insufficient Permission for Creating Agencies.; 2. If the fault persists, report the error information in errorMessage to technical personnel. |
| GES.7029 |  | The agency resource exceeds the quota limit. | Check whether the agency resource reaches the quota limit on the IAM page. |
| GES.7030 |  | Agency query error. | Check the error message for detailed information. |
| GES.7031 |  | Invalid binding type of an EIP. | Confirm the EIP binding type. The value can be either of the following: 1.auto_assign 2.bind_existing |
| GES.7032 |  | The EIP resource exceeds the quota limit. | Check whether the EIP resource reaches the quota limit on the VPC page. |
| GES.7033 |  | Invalid EIP ID. | If the EIP binding type is set to bind_existing, ensure that the EIP ID exists. |
| GES.7034 |  | Resources in the current AZ have been sold out. | Switch to another AZ and try again. |
| GES.7035 |  | Invalid region code. | Enter the correct region code. |
| GES.7036 |  | The target version is earlier than the current version. | A graph can only be upgraded to a later version. |
| GES.7037 |  | The graph is not in the Stopped state. | Check whether the graph is in the Stopped state. |
| GES.7038 |  | You cannot bind an EIP to a graph that has bound an EIP. | You cannot bind an EIP to a graph that has bound an EIP. |
| GES.7039 |  | You cannot unbind an EIP from a graph that has not bound an EIP. | You cannot unbind an EIP from a graph that has not bound an EIP. |
| GES.7040 |  | Failed to back up a graph. | Failed to restore a graph from the backup you select. |
| GES.7041 |  | Insufficient permission. | Insufficient permission. |
| GES.7042 |  | The graph is being created. | The graph is being created. |
| GES.7048 |  | Invalid graph operation. | Check whether the value of action_id is start, stop, import-graph, export-graph, clear-graph, or upgrade. |
| GES.7049 |  | The parameter does not exist. | Check whether the request body is consistent with that in the API reference. Mandatory parameters must be set. |
| GES.7050 |  | The parameter is empty. | Check whether the request body is consistent with that in the API reference. Mandatory parameters must be set. |
| GES.7051 |  | Components at the IaaS layer are faulty. | 1. If the network fluctuates, try again later.; 2. If the fault persists, obtain the log and contact customer service. |
| GES.7052 |  | Invalid CPU architecture of the graph instance. | Check whether the value of arch is set to x86_64 or aarch64 when the graph is created. |
| GES.7054 |  | The graph is being deleted or has been deleted. | This error occurs in concurrent deletion scenarios. Generally, a message indicating that the graph does not exist is displayed when you try again later. |
| GES.7056 |  | The graph of the current flavor cannot be scaled out. | Currently, ten-thousand-edge and ten-billion-edge graphs cannot be scaled out. Check whether the graph is a ten-thousand-edge or ten-billion-edge one. |
| GES.7057 |  | Invalid graph flavor for scale-out. | graphSizeTypeIndex in the scale-out request body can be set to 2, 3, 4, or 5, indicating the ten-million-edge, hundred-million-edge, billion-edge, or ten-billion-edge graph. |
| GES.7059 |  | The IaaS resources of the graph flavor to be scaled out are insufficient. | Check whether the compute resources are sufficient. For details about the IaaS resources required by each GES flavor, see the LLD. |
| GES.7061 |  | Failed to create the ECS because the resources are insufficient. | Check whether the compute resources are sufficient. For details about the IaaS resources required by each GES flavor, see the LLD. |
| GES.7062 |  | Failed to create the data disk. | Check the FusionStorage capacity or obtain the detailed error information from the returned errorMessage. |
| GES.7063 |  | Failed to create the system disk. | Check the FusionStorage capacity or obtain the detailed error information from the returned errorMessage. |
| GES.7064 |  | Failed to create the ECS. | See the returned errorMessage or download the microservice log on the management plane, search for the ID of failed task in the log, and contact IaaS O&M personnel. |
| GES.7065 |  | Failed to query the image because the image does not exist. | Check whether the image ID configured on the GES management plane exists. |
| GES.7066 |  | Failed to query the flavor. | Check whether the flavor ID configured on the GES management plane exists. |
| GES.7067 |  | Insufficient ECS quota. | Check whether the flavor ID configured on the GES management plane exists. |
| GES.7068 |  | Invalid request parameters. | During graph creation, parameters in the request for calling the IaaS API are invalid. Obtain detailed information based on the returned errorMessage and contact customer service. |
| GES.7069 |  | The metadata file is too large. | The metadata file on OBS or that in the request body exceeds 10 MB. |
| GES.7070 |  | Failed to parse the metadata file. | When creating metadata, the metadata file on OBS or in the request body does not comply with the metadata standards. Create a metadata file or request body correctly. |
| GES.8000 |  | Incorrect parameter format. | Check whether the request body is the same as that described in the document. |
| GES.8001 |  | Failed to query graph statistics. | 1. If the network fluctuates, try again later.; 2. If the fault persists, report the error information in errorMessage to technical personnel. |
| GES.8002 |  | Graph statistics query error. | 1. Check whether the token has expired. If it is expired, obtain a new one.; 2. If the fault persists, report the error information in errorMessage to technical personnel. |
| GES.8005 |  | Incorrect parameter. | 1.   Check whether the project ID in the URL is correct.; 2. Check whether the request header is correct, for example, whether X-Auth-Token is correct. |
| GES.8006 |  | Invalid resource access. | Check whether the project ID in the URL is correct. |
| GES.8007 |  | Invalid token. | Check whether the token is correct. |
| GES.8008 |  | An error occurs in the underlying authentication system. | Try again later or contact technical personnel. |
| GES.8011 |  | Failed to export a graph. | 1. Check whether the graph name is correct.; 2. Check whether the export path is correct.; 3. Check whether the account has the OBS write permission. |
| GES.8012 |  | Failed to clear a graph. | 1. If the network fluctuates, try again later.; 2. If the fault persists, report the error information in errorMessage to technical personnel. |
| GES.8013 |  | Failed to incrementally import data to the graph. | 1. If the network fluctuates, try again later.; 2. If the fault persists, report the error information in errorMessage to technical personnel. |
| GES.8020 |  | The current user does not have the required permission for granular permission control. | Grant permissions as the Security Administrator. |
| GES.8101 |  | Invalid filter criteria for edge queries. | Check whether format of the filter criteria for edge queries is correct. |
| GES.8102 |  | Invalid label for edge filtering queries. | Check whether the labels are in the correct JSON format. |
| GES.8103 |  | Both the condition and label of edge filtering queries are empty. | The condition and label of edge filtering queries cannot be both empty. |
| GES.8104 |  | Invalid edge filtering query sequence. | Check whether the edge filtering query sequence is valid. |
| GES.8105 |  | Failed to query edges that meet filter criteria. | 1. If the network fluctuates, try again later.; 2. If the fault persists, report the error information in errorMessage to technical personnel. |
| GES.8106 |  | The source vertex or target vertex in the edge details is empty. | Ensure that the source vertex or target vertex in the edge details cannot be empty. |
| GES.8107 |  | Failed to query edge details. | 1. If the network fluctuates, try again later.; 2. If the fault persists, report the error information in errorMessage to technical personnel. |
| GES.8108 |  | Edge details query error. | Try again later or contact technical personnel. |
| GES.8109 |  | Invalid edge filtering query operator. | Ensure that the values of edge filtering query operators are in, out, both, and edge. |
| GES.8110 |  | Parameter edges cannot be left blank. | Check whether the value of edges in the batch edge query request body is empty. |
| GES.8201 |  | Invalid label for vertex filtering queries. | Check whether the labels are in the correct JSON format. |
| GES.8202 |  | Invalid filter criteria for vertex queries. | 1. Check whether propertyName of the vertex query API is left blank.; 2. Check whether values of the vertex query API is left blank.; 3. If the fault persists, report the error information in errorMessage to technical personnel. |
| GES.8203 |  | Both the condition and label of vertex filtering queries are empty. | Ensure that the condition and label of vertex filtering queries are not both empty. |
| GES.8204 |  | Failed to query vertices that meet filter criteria. | 1. If the network fluctuates, try again later.; 2. If the fault persists, report the error information in errorMessage to technical personnel. |
| GES.8205 |  | Invalid vertex filtering query sequence. | In the vertex filtering query API, orderValue must be set to incr or decr. |
| GES.8206 |  | Both vertexid and vertextids exist. | vertexid and vertextids cannot coexist. |
| GES.8207 |  | Both vertexid and vertextids are empty. | The vertexid or vertextids parameter is empty. |
| GES.8208 |  | Incorrect vertextids format. | Check whether vertextids is a JSON array. |
| GES.8209 |  | Failed to query vertex details. | Check whether the graph name exists. |
| GES.8210 |  | Vertex details query error. | Try again later or contact technical personnel. |
| GES.8211 |  | Invalid vertex filtering query operator. | Ensure that values of vertex filtering query operators are inV, outV, bothV, and vertex. |
| GES.8212 |  | Failed to delete the vertex label. | Check whether the label exists. |
| GES.8213 |  | Failed to add the vertex label. | Check whether the label exists. |
| GES.8214 |  | Parameter vertices cannot be left blank. | Check whether the value of vertices in the batch vertex query request body is empty. |
| GES.8220 |  | Failed to update the vertex properties. | 1. If the network fluctuates, try again later.; 2. If the fault persists, report the error information in errorMessage to technical personnel. |
| GES.8221 |  | Failed to update the edge properties. | 1. If the network fluctuates, try again later.; 2. If the fault persists, report the error information in errorMessage to technical personnel. |
| GES.8301 |  | Failed to query a job. | 1. If the network fluctuates, try again later.; 2. If the fault persists, report the error information in errorMessage to technical personnel. |
| GES.8302 |  | Job query error. | Try again later or contact technical personnel. |
| GES.8303 |  | Failed to terminate a job. | 1. If the network fluctuates, try again later.; 2. If the fault persists, report the error information in errorMessage to technical personnel. |
| GES.8304 |  | Job termination error. | Try again later or contact technical personnel. |
| GES.8401 |  | The algorithm or graph name cannot be empty. | Ensure that the algorithm or graph name in not empty. |
| GES.8402 |  | Failed to run the algorithm. | 1. If the network fluctuates, try again later.; 2. Check whether the graph name in the algorithm running API is correct.; 3. If the fault persists, report the error information in errorMessage to technical personnel. |
| GES.8403 |  | Algorithm running error. | Try again later or contact technical personnel. |
| GES.8404 |  | Invalid algorithm running format. | 1. If the network fluctuates, try again later.; 2. If the fault persists, report the error information in errorMessage to technical personnel. |
| GES.8501 |  | The Gremlin command is not supported. | Replace the unsupported Gremlin statements: tryNext, explain, and tree. |
| GES.8502 |  | Failed to find the Gremlin configuration file. | Try again later or contact technical personnel. |
| GES.8503 |  | Gremlin query failed. | 1. If the network fluctuates, try again later.; 2. If the fault persists, report the error information in errorMessage to technical personnel. |
| GES.8504 |  | Gremlin query error. | Try again later or contact technical personnel. |
| GES.8505 |  | The Gremlin query statement does not contain the command field. | Ensure that the Gremlin query statement does not contain the command field. |
| GES.8506 |  | The size of the Gremlin query request statements exceeds the upper limit. | The current limit is 64 MB. |
| GES.8601 |  | Gremlin service unavailable. | Try again later or contact technical personnel. |
| GES.8602 |  | Engine service unavailable. | Try again later or contact technical personnel. |
| GES.8603 |  | Failed to create an index | 1. Check whether the index name contains only letters, digits, hyphens (-), and underscores (_).; 2. Check whether the index parameter type complies with that specified by the API. |
| GES.8604 |  | Failed to delete an index | 1. Check whether the graph name is correct.; 2. Check whether the index name is correct.; 3. Check whether Method type of the request is delete. |
| GES.8605 |  | Failed to query an index | 1. If the network fluctuates, try again later.; 2. If the fault persists, report the error information in errorMessage to technical personnel. |
| GES.8609 |  | The request body for querying path details is invalid. | 1. Check whether the graph name is correct.; 2. Check whether the parameter format of the API for querying path details is correct.; 3. If the fault persists, report the error information in errorMessage to technical personnel. |
| GES.8610 |  | The path parameter of the request body for querying path details is invalid. | 1. Check whether the parameter format of the API for querying path details is correct.; 2. Check whether the mandatory parameters of the API for querying path details are set.; 3. If the fault persists, report the error information in errorMessage to technical personnel. |
| GES.8611 |  | Failed to query path details. | 1. If the network fluctuates, try again later.; 2. If the fault persists, report the error information in errorMessage to technical personnel. |
| GES.8612 |  | The operation of querying path details is not supported. | 1. If the network fluctuates, try again later.; 2. If the fault persists, report the error information in errorMessage to technical personnel. |
| GES.8801 |  | Failed to add a label to metadata. | 1. Check whether the label to be added already exists.; 2. Check whether the format of the parameter for adding the label is correct.; 3. Check whether the mandatory parameters for adding the label are set. |
| GES.8803 |  | Failed to query the metadata. | 1. Check whether the graph to be queried exists.; 2. Check whether the value of graphName in the API for querying graph metadata is correct. |
| GES.8804 |  | Metadata query error. | Try again later or contact technical personnel. |
| GES.8806 |  | K-Hop query with filter criteria failed. | 1. If the network fluctuates, try again later.; 2. If the fault persists, report the error information in errorMessage to technical personnel. |

