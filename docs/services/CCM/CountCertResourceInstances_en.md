# CountCertResourceInstances

This API is used to query the number of the certificates by tags.

- Service: CCM (CCM)
- API Version: v1
- Request: `POST /v1/private-certificates/resource-instances/count`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --limit
    optional    integer    body    Records on each page. The values can be: 
    - **10**: Each page contains 10 resource records. 
    - **20**: Each page contains 20 resource records. 
    - **50**: Each page contains 50 resource records.
  --matches.[N].key
    optional    string    body    Tag key. 
    It can contain letters in Chinese, Spanish, or Portuguese, digits, spaces, and the following characters in UTF-8 format: _ . : = + - @
  --matches.[N].value
    optional    string    body    Tag value. 
    It can contain letters in Chinese, Spanish, or Portuguese, digits, spaces, and the following characters in UTF-8 format: _ . : / = + - @
  --offset
    optional    integer    body    Index position. The query will start from the next records from the position specified by **offset**.
  --tags.[N].key
    optional    string    body    Tag key. 
    It can contain letters in Chinese, Spanish, or Portuguese, digits, spaces, and the following characters in UTF-8 format: _ . : = + - @
  --tags.[N].values.[N]
    optional    array<string>    body    Tag value list. 
    Each value can contain letters in Chinese, Spanish, or Portuguese, digits, spaces, and the following characters in UTF-8 format: _ . : = + - @
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CCM CountCertResourceInstances --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CCM CountCertResourceInstances --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "limit": 0,
    "matches": [
      {
        "key": "string",
        "value": "string"
      }
    ],
    "offset": 0,
    "tags": [
      {
        "key": "string",
        "values": [
          {}
        ]
      }
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CCM CountCertResourceInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total_count
    integer    Total number of records.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "total_count": 1
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "PCA.XXX",
  "error_msg": "XXX"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "PCA.XXX",
  "error_msg": "XXX"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "PCA.XXX",
  "error_msg": "XXX"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "PCA.XXX",
  "error_msg": "XXX"
}
```
### Error response example (HTTP 500)

```json
{
  "error_code": "PCA.XXX",
  "error_msg": "XXX"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
