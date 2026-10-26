# UpdateValueList

This API is used to modify a reference table.

- Service: WAF (WAF)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/waf/valuelist/{{valuelistid}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --valuelistid
    required    string    path    **Definition**
    Reference table ID. It can be obtained by calling the ListValueList API.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --enterprise_project_id
    optional    string    query    **Definition**
    Obtain the enterprise project ID by calling the **ListEnterpriseProject** API of Enterprise Project Management Service (EPS). To obtain the resource details in all enterprise projects of a user, set this parameter to **all_granted_eps**.
    **Constraints**
    N/A
    **Range**
     - **0**: the default enterprise project.
     - **all_granted_eps**: all enterprise projects.
     - *A specific enterprise project ID*: Enter a maximum of 36 characters.
    **Default Value**
    0
  --name
    required    string    body    **Definition**
    Reference table name. Only digits, letters, hyphens (-), underscores (_), and periods (.) are allowed.
    **Constraints**
    Length range: [1, 256]
    **Range**
    N/A
    **Default Value**
    N/A
  --type
    required    string    body    **Definition**
    Reference table type.
    **Constraints**
    The password cannot be changed.
    **Range**
     - **url**
     - **params**
     - **ip**
     - **cookie**
     - **referer**
     - **user-agent**
     - **header**
     - **response_code**
     - **response_header**
     - **response_body**
    **Default Value**
    N/A
  --description
    optional    string    body    Reference table description. The value contains a maximum of 128 characters.
  --values.[N]
    optional    array<string>    body    Value of the reference table
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WAF UpdateValueList --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WAF UpdateValueList --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "description": "value",
    "name": "value",
    "type": "value",
    "values": [
      {}
    ]
  },
  "path": {
    "project_id": "value",
    "valuelistid": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud WAF UpdateValueList --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    ID of the reference table
  name
    string    Reference table name.
  type
    string    **Definition**
    Reference table type.
    **Constraints**
    N/A
    **Range**
     - **url**
     - **params**
     - **ip**
     - **cookie**
     - **referer**
     - **user-agent**
     - **header**
     - **response_code**
     - **response_header**
     - **response_body**
    
    **Default Value**
    N/A
  description
    string    Reference table description
  values.[N]
    array<string>    Value of the reference table
  producer
    integer    Source of the reference table. 
     - **1**: The reference table was created by you.
     - **2**: The reference table was created by the intelligent access control protection.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "description": "demo",
  "id": "63b1d9edf2594743bc7c6ee98527306c",
  "name": "RPmvp0m4",
  "producer": 1,
  "type": "response_code",
  "values": [
    "500"
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 401)

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "details": [
    "string"
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
