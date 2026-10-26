# GetVolumeDetailList

Query the detailed list of EVS disks.


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `POST /rest/orchestration/v3.0/fcevs/volumes`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Language
    optional    string    header    Indicates a language information.
  --cloud_infra_id
    required    string    body    Indicates a Cloud Resource Pool ID.
  --az_id
    optional    string    body    Indicate the ID of an available partition.
  --datastore_list.[N]
    optional    array<string>    body    Indicates datastore lists.
  --id
    optional    string    body    Indicates the ID of an EVS disk.
  --limit
    optional    string    body    Indicates the number of returned EVS disks. The value ranges from 1 to 100.
  --name
    optional    string    body    Indicates the name of an EVS disk. A fuzzy query is supported.
  --search_user_id
    optional    string    body    Indicates the ID of the VDC operator to which the EVS disk belongs.
  --start
    optional    string    body    query start position. The valid value can be EVS disk ID.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS GetVolumeDetailList --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS GetVolumeDetailList --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "az_id": "value",
    "cloud_infra_id": "value",
    "datastore_list": [
      {}
    ],
    "id": "value",
    "limit": "value",
    "name": "value",
    "search_user_id": "value",
    "start": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS GetVolumeDetailList --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "total": 1,
  "volumes": [
    {
      "attachments": [
        {
          "cluster_urn": "xx",
          "server_id": "111111",
          "server_name": "ecs-001",
          "server_status": "running"
        }
      ],
      "az_id": "4616189618054758401",
      "az_name": "az01",
      "created_at": "2014-03-07 15:51:43",
      "expired_at": "2014-03-07 15:51:43",
      "id": "cdfec13e-93e7-470f-98f7-330e9aecb2e2",
      "name": "0000",
      "project_id": "1111111111111",
      "size": 1,
      "status": "USE",
      "type": "normal",
      "user_id": "25217807164b4bdcb32f129d73dd2e72"
    }
  ]
}
```

## Common Error Codes

No built-in error code data for this service.
