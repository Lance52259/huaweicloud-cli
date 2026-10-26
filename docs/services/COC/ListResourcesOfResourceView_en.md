# ListResourcesOfResourceView

Query the aggregated resources of the CMDB cross-account resource view.

- Service: COC (COC)
- API Version: v1
- Request: `GET /v1/resource/views/resources`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --limit
    required    integer    query    maximum number of return.
  --view_id
    required    string    query    view id.
  --offset
    optional    string    query    Used for pagination queries.
  --provider
    optional    string    query    Cloud Service Name.
  --type
    optional    string    query    Resource Type Name.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud COC ListResourcesOfResourceView --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud COC ListResourcesOfResourceView --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "limit": 1,
    "offset": "value",
    "provider": "value",
    "type": "value",
    "view_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud COC ListResourcesOfResourceView --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  data.[N].id
    string    unique id
  data.[N].view_id
    string    view id.
  data.[N].rms_resource_id
    string    corresponding to the id value in the rms_resource collection.
  data.[N].resource_id
    string    resource id.
  data.[N].domain_id
    string    tenant id.
  data.[N].name
    string    resource name.
  data.[N].ep_id
    string    enterprise project id
  data.[N].ep_name
    string    enterprise project name
  data.[N].project_id
    string    project id in OpenStack
  data.[N].provider
    string    cloud service name.
  data.[N].type
    string    resource type.
  data.[N].region_id
    string    region id
  data.[N].tags.[N].key
    string    Label key
  data.[N].tags.[N].value
    string    Label value
  data.[N].properties
    object    additional field information for storage resources.
  data.[N].ingest_properties
    object    data Collection Attributes.
  data.[N].agent_id
    string    uniagent id.
  data.[N].agent_state
    string    uniagent status.
  data.[N].inner_ip
    string    resource intranet ip.
  data.[N].associated_group_list
    object    bound resource group information list
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "data": [
    {
      "agent_id": null,
      "agent_state": null,
      "associated_group_list": null,
      "domain_id": "dc2d76541f754d68a4c8d150262d92c2",
      "ep_id": "9d414beb-88b7-4ea8-9e61-1ebb64876849",
      "ep_name": "COC",
      "id": "674034ed9de91350a4753232",
      "ingest_properties": null,
      "inner_ip": null,
      "name": "runbook-test-0088ab2test",
      "project_id": "10a6c23c2a1044779794798beb067c94",
      "properties": {
        "ExtVolumesAttached": [
          {
            "bootIndex": "0",
            "device": "/dev/vda",
            "id": "f85d484e-f502-43e2-9f99-3add086884ef"
          }
        ],
        "OsDcfDiskConfig": "MANUAL",
        "OsExtAz": "cn-north-7c",
        "OsExtStsPowerState": 4,
        "OsExtStsVmState": "stopped",
        "OsSrvUsgLaunchedAt": "2023-06-27T08:35:10.000000",
        "accessIpv4": "",
        "accessIpv6": "",
        "addresses": [
          {
            "OsExtIpsMacAddr": "fa:16:3e:f0:48:a6",
            "OsExtIpsPortId": "1f653e40-423d-4df0-b539-16c3cfd2a2bd",
            "OsExtIpsType": "fixed",
            "addr": "192.168.0.94",
            "primary": true,
            "version": 4
          }
        ],
        "configDrive": "",
        "flavor": {
          "disk": "0",
          "id": "s6.small.1",
          "name": "s6.small.1",
          "ram": "1024",
          "vcpus": "1"
        },
        "hostId": "387bf199de0b370202251e0db98291285b8b5849b5df74bec036abae",
        "hostName": "runbook-test-0088",
        "hostStatus": "UP",
        "locked": false,
        "metadata": {
          "chargingMode": "0",
          "ecmResStatus": "",
          "imageName": "Public-CAD-HCE-BaseTemplate-2.0.2312.1-x86_64-Standard",
          "meteringImageId": "5086e876-a5c2-4d45-a734-1e0c0f664730",
          "meteringImageType": "gold",
          "meteringResourcesPerCode": "s6.small.1.linux",
          "osBit": "64",
          "osType": "Linux",
          "vpcId": "44cec12a-3d51-4101-962e-c973fc4ea948"
        },
        "osextsrvattr": {
          "host": "dd9e17d37e277347b5c29e6ee04c9f5e2aafe6e4a84596c541c48179",
          "hostName": "runbook-test-0088",
          "hypervisorHostName": "c3a03e89b2504db22be4a695b862662205800ca4ac466a8f8d177e60",
          "instanceName": "instance-008def4e",
          "kernelId": "",
          "launchIndex": 0,
          "ramdiskId": "",
          "reservationId": "r-lljtv8ct",
          "rootDeviceName": "/dev/vda"
        },
        "schedulerHints": {},
        "securityGroup": [
          {
            "id": "9e262f72-2f9a-4534-8a56-412710913895",
            "name": "default"
          }
        ],
        "status": "SHUTOFF",
        "userId": "9fec03ee5b1040818b91bef6e16213df"
      },
      "provider": "ecs",
      "region_id": "cn-north-7",
      "resource_id": "0228b9bb-7567-49ca-9707-4d851a863ec4",
      "rms_resource_id": "6569f4f04552f23e97babff3",
      "tags": [
        {
          "key": "FASA",
          "value": "gdsa"
        },
        {
          "key": "ID3",
          "value": "123456789"
        },
        {
          "key": "ID",
          "value": "123456789"
        },
        {
          "key": "43243",
          "value": "45RT"
        },
        {
          "key": "ID2",
          "value": "123456789"
        }
      ],
      "type": "cloudservers",
      "view_id": "674034ec9de91350a4753230"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
