# ShowCIInstance

Query the data of a CI instance.

- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `GET /rest/tenant-resource/v1/instances/{{class-name}}/{{instance-id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud ManageOneOCHCS ShowCIInstance --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneOCHCS ShowCIInstance --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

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

```bash
hcloud ManageOneOCHCS ShowCIInstance --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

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
