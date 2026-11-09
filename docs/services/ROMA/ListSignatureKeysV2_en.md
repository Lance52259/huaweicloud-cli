# ListSignatureKeysV2

This API is used to query all the signature keys.

- Service: ROMA (ROMA)
- API Version: v2
- Request: `GET /v2/{{project_id}}/apic/instances/{{instance_id}}/signs`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID.
  --id
    optional    string    query    Signature key ID.
  --limit
    optional    integer    query    Number of items displayed on each page.
  --name
    optional    string    query    Signature key name.
  --offset
    optional    integer    query    Offset from which the query starts. If the offset is less than 0, the value is automatically converted to 0.
  --precise_search
    optional    string    query    Parameter name for exact matching. If multiple parameters need to support exact match, separate them with commas (,).
    
     Currently, only name is supported.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ROMA ListSignatureKeysV2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ROMA ListSignatureKeysV2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "id": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "precise_search": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ROMA ListSignatureKeysV2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  size
    integer    Length of the returned resource list.
  total
    integer    Number of resources that match the query conditions.
  signs.[N]
    array<string>    Signature key list.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "signs": [
    {
      "bind_num": 0,
      "create_time": "2018-02-06T12:17:36Z",
      "id": "0b0e8f456b8742218af75f945307173c",
      "ldapi_bind_num": 0,
      "name": "signature_demo",
      "sign_key": "signkeysignkey",
      "sign_secret": "signsecretsignsecretsignsecretsignsecret",
      "sign_type": "hmac",
      "update_time": "2018-02-07T02:00:27.964766Z"
    },
    {
      "bind_num": 0,
      "create_time": "2020-07-30T03:56:58Z",
      "id": "9dc388382fba485aadd19f932303f4c9",
      "ldapi_bind_num": 0,
      "name": "Signature_udlu",
      "sign_key": "ca50c5b670044c83b5b890a9a68a30d5",
      "sign_secret": "9ce16b029034464898ee33540c42e16a",
      "sign_type": "hmac",
      "update_time": "2020-07-30T03:56:58Z"
    }
  ],
  "size": 2,
  "total": 2
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "APIG.2012",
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
