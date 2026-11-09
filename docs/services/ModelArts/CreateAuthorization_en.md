# CreateAuthorization

This API is used to configure ModelArts authorization. 
This API applies to the following scenario: When IAM users need to be granted the permission to access ModelArts, the administrator can use this API to configure authorization. Before using this API, the administrator must have the Security Administrator permission configured in IAM, and access keys must be configured for the IAM users. After the authorization is configured, IAM users are granted the permission to access ModelArts resources so that they can use functions such as training management, development environment, data management, and real-time services. If the administrator does not have the required permission or an IAM user does not exist, the API will return an error message.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `POST /v2/{{project_id}}/authorizations`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --content
    required    string    body    **Definition**: Authorization content.
    **Constraints**:
    - When the authorization type is agency, this field is the agency name.
    - When the authorization type is access key, this field is the access key ID (AK).
    
    **Range**: Length between 0 and 128 characters.
    **Default Value**: N/A
  --secret_key
    optional    string    body    **Definition**: Secret access key (SK).
    **Constraints**: This field is required only when the authorization type is access key.
    **Range**: The value must contain 40 characters. Letters and digits are allowed.
    **Default Value**: N/A
  --type
    optional    string    body    **Definition**: Authorization type. **Agency** is recommended.
    **Constraints**: N/A
    **Range**
    - **agency**: authorization through an agency
    - **credential**: authorization through an access Key (AK/SK)
    
    **Default Value**: N/A
  --user_id
    optional    string    body    **Definition**: user ID. For details, see [Obtaining a Username and ID](modelarts_03_0006.xml). If **user_id** is set to **all**, all IAM users are authorized. If some IAM users have been authorized, the authorization setting will be updated. This parameter is mandatory only if the authorization method is set to **Agency**.
    **Constraints**: N/A
    **Range**: The value must contain 3 to 32 characters. Letters, digits, and hyphens (-) are allowed.
    **Default Value**: N/A
  --user_name
    optional    string    body    **Definition**: Username.
    **Constraints**: If **user_id** is set to **all-users**, all users will be displayed.
    **Range**: N/A
    **Default Value**: N/A
  --user_type
    optional    string    body    **Definition**: User type.
    **Constraints**: N/A
    **Range**
    - **iam**: IAM user. The **user_id** field is mandatory.
    - **federate**: federated user. The **user_name** field is mandatory, and the **user_id** field is not required.
    - **federation-group**: federated user group. The **user_id** field is mandatory, and its value is the ID of the federated user group.
    - **grant**: agency. The **user_id** field is mandatory, and its value is the agency ID.
    - **all-users**: all users. The **user_id** field is mandatory, and its value is **all**.
    
    **Default Value**: **IAM**
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ModelArts CreateAuthorization --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ModelArts CreateAuthorization --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "content": "modelarts_agency",
    "secret_key": "****ypbrPP2EKBdmzfi2EaR0DOVCFvPizLjL****",
    "type": "agency",
    "user_id": "****d80fb058844ae8b82aa66d9fe****",
    "user_name": "string",
    "user_type": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ModelArts CreateAuthorization --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  
    object    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": "true"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
