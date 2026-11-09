# ImportMicroservice

This API is used to import a microservice.

- Service: APIG (APIG)
- API Version: v2
- Request: `POST /v2/{{project_id}}/apigw/instances/{{instance_id}}/microservice/import`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Gateway ID, which can be obtained from the gateway information on the APIG console.
  --apis.[N].req_uri
    required    string    body    Request address, which can contain request parameters enclosed with braces ({}). For example, /getUserInfo/{userId}. Special characters, such as asterisks (*), slashes (/), percent signs (%), hyphens (-), underscores (_), and periods (.), are allowed. It can contain a maximum of 512 characters and must comply with URI specifications.
    
    /apic/health_check is the preset health check path of APIG. If req_method=GET is passed, req_uri=/apic/health_check is not supported.
    
    > The address must comply with the URI specifications.
  --service_type
    required    string    body    Microservice center type. Options:
    - CSE: CSE microservice registration center
    - CCE: CCE workload
    - CCE_SERVICE: CCE service (not supported)
    - NACOS: Nacos registration center. **nacos_info** is mandatory.
  --apis.[N].match_mode
    optional    string    body    API matching mode.
    - SWA: Prefix match.
    - NORMAL: Exact match.
    
    Default value: NORMAL
  --apis.[N].name
    optional    string    body    API name.
    
    Start with a letter or digit, and use only letters, digits, and these special characters: -_./:()
  --apis.[N].req_method
    optional    string    body    Request method.
  --auth_type
    optional    string    body    API authentication mode. By default, authentication is not required. 
    - NONE
    - APP
    - IAM
  --backend_timeout
    optional    integer    body    Timeout allowed for APIG to request the backend service. You can set the maximum timeout using the backend_timeout configuration item. The maximum value is 600,000, and the default value is 5000.
    
    Unit: ms.
  --cce_info.app_name
    optional    string    body    App name. Start with a letter, and include only letters, digits, periods (.), hyphens (-), and underscores (_). (1 to 64 characters)
  --cce_info.cluster_id
    optional    string    body    CCE cluster ID.
  --cce_info.label_key
    optional    string    body    Service label key. Start with a letter or digit, and use only letters, digits, and these special characters: -_./:(). (1 to 64 characters)
  --cce_info.label_value
    optional    string    body    Service label value. Start with a letter, and include only letters, digits, periods (.), hyphens (-), and underscores (_). (1 to 64 characters)
  --cce_info.labels.[N].label_name
    optional    string    body    Tag name.
    
    Start and end with a letter or digit. Use only letters, digits, hyphens (-), underscores (_), and periods (.). (Max. 63 characters.)
  --cce_info.labels.[N].label_value
    optional    string    body    Tag value.
    
    Start and end with a letter or digit. Use only letters, digits, hyphens (-), underscores (_), and periods (.). (Max. 63 characters.)
  --cce_info.namespace
    optional    string    body    Namespace.
  --cce_info.port
    optional    integer    body    Listening port No. of the workload.
  --cce_info.version
    optional    string    body    Workload version.
  --cce_info.workload_type
    optional    string    body    Workload type.
    - deployment
    - statefulset
    - daemonset
  --cce_service_info.cluster_id
    optional    string    body    CCE cluster ID.
  --cce_service_info.namespace
    optional    string    body    Namespace. 1 to 63 characters. Use lowercase letters, digits, and hyphens (-). Start with a letter and end with a letter or digit.
  --cce_service_info.port
    optional    integer    body    Service listening port. For a multi-port service, you only need to enter one port number.
  --cce_service_info.service_name
    optional    string    body    Service name. Start with a letter, and use only letters, digits, periods (.), hyphens (-), and underscores (_). (1 to 64 characters)
  --cors
    optional    boolean    body    Whether CORS is supported. By default, it is not supported.
    - true: Supported.
    - false: Not supported.
  --cse_info.engine_id
    optional    string    body    Microservice engine ID.
  --cse_info.service_id
    optional    string    body    Microservice ID.
  --cse_info.version
    optional    string    body    Microservice version.
  --group_info.app_id
    optional    string    body    Integration application to which the new group belongs. This parameter is required when group_id is empty.
  --group_info.group_id
    optional    string    body    An existing group. If this parameter is left empty, a new group is created.
  --group_info.group_name
    optional    string    body    Name of the API group. This parameter is required when group_id is empty.
    
    Enter 3 to 255 characters, starting with a letter or digit. Only letters, digits, and these special characters are allowed: -_./:()
  --nacos_info.cluster_name
    optional    string    body    Cluster name. The default value is **DEFAULT**. Only letters, numbers, hyphens (-), underscores (_) are allowed. Max.: 64 characters
  --nacos_info.group_name
    optional    string    body    Group name. The default value is **DEFAULT_GROUP**. Only letters, numbers, hyphens (-), underscores (_), periods (.), and colons (:) are allowed. Max.: 128 characters
  --nacos_info.namespace
    optional    string    body    Namespace ID. If the default namespace **public** is used, leave this parameter empty. Only letters, numbers, hyphens (-), underscores (_) are allowed. Max.: 64 characters
  --nacos_info.server_config.[N].grpc_port
    optional    integer    body    gRPC port number of the Nacos server. Default: port number + 1000 Range: 1–65535.
  --nacos_info.server_config.[N].ip_address
    optional    string    body    IP address of the Nacos server.
  --nacos_info.server_config.[N].port
    optional    integer    body    Port number of the Nacos server. Range: 1–65535.
  --nacos_info.service_name
    optional    string    body    Microservice name. The value cannot start with @ or contain @@. Max.: 512 characters
  --nacos_info.user_info.password
    optional    string    body    Nacos password.
  --nacos_info.user_info.user_name
    optional    string    body    Nacos username.
  --protocol
    optional    string    body    Request protocol used by APIG to access the microservice.
    - HTTP
    - HTTPS
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud APIG ImportMicroservice/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud APIG ImportMicroservice/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "apis": [
      {
        "match_mode": "NORMAL",
        "name": "api_name",
        "req_method": "GET",
        "req_uri": "/test"
      }
    ],
    "auth_type": "IAM",
    "backend_timeout": 3000,
    "cce_info": {
      "app_name": "name",
      "cluster_id": "fde2c21c-5bd9-40f0-ad6a-81e4b6782805a",
      "label_key": "app",
      "label_value": "value",
      "labels": [
        {
          "label_name": "clusterid",
          "label_value": "c429700c-5dc4-482a-9c0e-99f6c0635113"
        }
      ],
      "namespace": "default",
      "port": 80,
      "version": "v1",
      "workload_type": "deployment"
    },
    "cce_service_info": {
      "cluster_id": "fde2c21c-5bd9-40f0-ad6a-81e4b6782805a",
      "namespace": "default",
      "port": 80,
      "service_name": "name"
    },
    "cors": false,
    "cse_info": {
      "engine_id": "fde2c21c-5bd9-40f0-ad6a-81e4b6782805a",
      "service_id": "92919f98fba80c2df13cc285c983946c90e635ff",
      "version": "1.0.0"
    },
    "group_info": {
      "app_id": "9d075537ff314a5e8e5c98bf29549b89",
      "group_id": "9d075537ff314a5e8e5c98bf29549b89",
      "group_name": "api_group_001"
    },
    "nacos_info": {
      "cluster_name": "string",
      "group_name": "string",
      "namespace": "e525eafa-f7d7-4029-83d9-008937f9d468",
      "server_config": [
        {
          "grpc_port": 0,
          "ip_address": "127.0.0.1",
          "port": 0
        }
      ],
      "service_name": "string",
      "user_info": {
        "password": "string",
        "user_name": "string"
      }
    },
    "protocol": "HTTPS",
    "service_type": "CSE"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud APIG ImportMicroservice/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  api_group_id
    string    API group ID.
  apis.[N].id
    string    API ID.
  apis.[N].match_mode
    string    API matching mode.
    - SWA: Prefix match.
    - NORMAL: Exact match.
    Default value: SWA
  apis.[N].name
    string    API name.
  apis.[N].req_method
    string    Request method.
  apis.[N].req_uri
    string    Request path.
  vpc_channel_id
    string    VPC channel ID.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "api_group_id": "6329eaa17736412b988536179cd8d662",
  "apis": [
    {
      "id": "72e667087fe140529f81995b213dadbe",
      "match_mode": "SWA",
      "name": "api1",
      "req_method": "ANY",
      "req_uri": "/test"
    }
  ],
  "vpc_channel_id": "9d075537ff314a5e8e5c98bf29549b89"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "APIG.2011",
  "error_msg": "Invalid parameter value,parameterName:name. Please refer to the support documentation"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "APIG.1002",
  "error_msg": "Incorrect token or token resolution failed"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "APIG.1005",
  "error_msg": "No permissions to request this method"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "APIG.3030",
  "error_msg": "The instance does not exist;id:f0fa1789-3b76-433b-a787-9892951c620ec"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "APIG.9999",
  "error_msg": "System error"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
