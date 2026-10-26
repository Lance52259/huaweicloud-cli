# BatchDeleteMembers

This API is an extension one and used to stop sharing images by deleting tenants with whom the image is shared in batches.
This API is an asynchronous one. If job_id is returned, the task is successfully delivered. You need to query the status of the asynchronous task. If the status is success, the task is successfully executed. If the status is failed, the task fails. For details about how to query the status of an asynchronous task, see Asynchronous Job Query.

- Service: IMS (IMS)
- API Version: v2
- Request: `DELETE /v1/cloudimages/members`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --images.[N]
    required    array<string>    body    Specifies the image IDs.
  --projects.[N]
    required    array<string>    body    Specifies the project IDs.
  --domains.[N]
    optional    array<string>    body    Specifies the account IDs.
  --organizations.[N]
    optional    array<string>    body    Specifies the organization URNs.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud IMS BatchDeleteMembers --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud IMS BatchDeleteMembers --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "domains": [
      {}
    ],
    "images": [
      {}
    ],
    "organizations": [
      {}
    ],
    "projects": [
      {}
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud IMS BatchDeleteMembers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    Specifies the asynchronous job ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "edc89b490d7d4392898e19b2deb34797"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
