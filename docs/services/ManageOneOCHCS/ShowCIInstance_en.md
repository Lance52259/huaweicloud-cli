# ShowCIInstance

Query the data of a CI instance.

- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `GET /rest/tenant-resource/v1/instances/{{class-name}}/{{instance-id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --class-name
    required    string    path    Indicates the name of a resource class. The value is selected from resource types provided in  *Resources* *Northbound* *Model*.
  --instance-id
    required    string    path    Indicates the instance ID. Set it to the same value as **id** in the response parameters in "Querying the Data of a Specified CI Instance".
  --contentSelector
    optional    string    query    Indicates the field to be returned. All fields are returned by default in the format of ["attr1","attr2"]. If **groupName** has been set, **contentSelector** belongs to the attribute group.
  --groupName
    optional    string    query    Indicates the name of the group to which the returned attribute belongs. By default, attributes in an attribute group are not returned.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneOCHCS ShowCIInstance --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneOCHCS ShowCIInstance --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "class-name": "value",
    "instance-id": "value"
  },
  "query": {
    "contentSelector": "value",
    "groupName": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneOCHCS ShowCIInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "class_Id": 1016,
  "class_Name": "TENANT_DOMAIN",
  "createdDate": "",
  "email": "",
  "enabled": "true",
  "enterpriseName": "",
  "extendInfo": "",
  "id": 192900013699462,
  "last_Modified": 1493373379562,
  "name": "DOMAIN_007008",
  "nativeId": "trend_test12",
  "ownerId": 1125103277044845400,
  "phone": "",
  "regionName": "",
  "resId": 5594342420150366000,
  "serviceNativeId": "",
  "serviceType": "",
  "taskId": 20170422000001904
}
```

## Common Error Codes

No built-in error code data for this service.
