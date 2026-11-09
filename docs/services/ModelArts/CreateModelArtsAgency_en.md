# CreateModelArtsAgency

This API is used to create an agency so that ModelArts can access dependent services such as OBS, SWR, and IEF.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `POST /v2/{{project_id}}/agency`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --agency_name_suffix
    optional    string    body    Agency name suffix.
    
    The parameter contains a maximum of 50 characters.
    
    The agency name prefix is consistently to be **ma_agency**.
    
    For example, if the value of this parameter is **iam-user01**, the name of the created agency is **ma_agency_iam-user01**.
    
    The value of this parameter is left blank by default, indicating that an agency named **modelarts_agency** is created.
  --agency_services.[N].actions.[N]
    optional    array<string>    body    ** **: Fine-grained permission operation list of the service. The format is Service:Resource:Operation, for example, "evs:volumes:delete."
    **Constraints**: N/A
    ** Value range**: The value can contain a maximum of 256 characters.
    ** The default value ** is empty.
  --agency_services.[N].service_id
    optional    string    body    **Definition**: Service ID Service ID, which identifies the target cloud service. For example, 19 indicates EVS.
    **Constraints**: N/A
    ** Value range**: The value can contain a maximum of 64 characters.
    ** The default value ** is empty.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ModelArts CreateModelArtsAgency --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ModelArts CreateModelArtsAgency --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "agency_name_suffix": "iam-user01",
    "agency_services": [
      {
        "actions": [
          {}
        ],
        "service_id": 19
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ModelArts CreateModelArtsAgency --cli-profile=profileName --cli-jsonInput=request.json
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
  "agency_name": "ma_agency_iam-user01"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
