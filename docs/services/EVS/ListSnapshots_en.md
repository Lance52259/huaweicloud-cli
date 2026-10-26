# ListSnapshots

This API is used to query details about EVS snapshots.

- Service: EVS (EVS)
- API Version: v2
- Request: `GET /v2/{{project_id}}/cloudsnapshots/detail`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --availability_zone
    optional    string    query    The AZ of the snapshot's source disk.
  --dedicated_storage_id
    optional    string    query    The dedicated storage pool ID.
  --dedicated_storage_name
    optional    string    query    The dedicated storage pool name.
  --enterprise_project_id
    optional    string    query    The enterprise project ID, which is used for filtering.
    If **all_granted_eps** is transferred, the disks in all enterprise projects that are within the permission scope will be queried.
    > 
    > 
    >
    >For details about how to obtain enterprise project IDs and enterprise project features, see [Overview](https://support.huaweicloud.com/intl/en-us/usermanual-em/en-us_topic_0123692049.html).
  --id
    optional    string    query    The snapshot ID for filtering. Multiple IDs can be transferred for filtering. The format is *id=id1&id=id2&id=id3*.
  --limit
    optional    integer    query    The maximum number of query results that can be returned. The value must be an integer greater than 0. The default value is **1000**.
  --name
    optional    string    query    The snapshot name. You can enter up to 64 characters.
  --offset
    optional    integer    query    The offset. This parameter is used when snapshots are queried by page and is used together with the **limit** parameter. For example, there are a total of 30 snapshots. If you set **offset** to **11** and **limit** to **10**, the query starts from the twelfth snapshot, and a maximum of 10 snapshots can be queried at a time.
  --service_type
    optional    string    query    The service type. The value can be **EVS**, **DSS**, or **DESS**.
  --status
    optional    string    query    The snapshot status. For details, see [EVS Snapshot Status](https://support.huaweicloud.com/intl/en-us/api-evs/evs_04_0041.html).
  --volume_id
    optional    string    query    The ID of the snapshot's source disk.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud EVS ListSnapshots --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud EVS ListSnapshots --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "availability_zone": "value",
    "dedicated_storage_id": "value",
    "dedicated_storage_name": "value",
    "enterprise_project_id": "value",
    "id": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "service_type": "value",
    "status": "value",
    "volume_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud EVS ListSnapshots --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    The total number of snapshots. This value is not affected by the **limit** parameter.
  snapshots.[N].id
    string    The snapshot ID.
  snapshots.[N].status
    string    The snapshot status.
  snapshots.[N].name
    string    The snapshot name.
  snapshots.[N].description
    string    The snapshot description.
  snapshots.[N].created_at
    string    The time when the snapshot was created.
  snapshots.[N].updated_at
    string    The time when the snapshot was updated.
  snapshots.[N].metadata.{*}
    string    The snapshot metadata.
  snapshots.[N].volume_id
    string    The snapshot's source disk.
  snapshots.[N].size
    integer    The snapshot size.
  snapshots.[N].os-extended-snapshot-attributes:project_id
    string    The project ID.
  snapshots.[N].os-extended-snapshot-attributes:progress
    string    The snapshot creation progress.
  snapshots.[N].dedicated_storage_id
    string    The dedicated storage pool ID.
  snapshots.[N].dedicated_storage_name
    string    The dedicated storage pool name.
  snapshots.[N].service_type
    string    The service type.
  snapshots_links.[N].href
    string    Corresponding shortcut link.
  snapshots_links.[N].rel
    string    Shortcut link marker name.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 3,
  "snapshots": [
    {
      "created_at": "2018-05-30T03:14:44.457975",
      "id": "fc05d5d7-7e99-42fb-b6f2-9ddd1b990e67",
      "metadata": {},
      "name": "test03",
      "os-extended-snapshot-attributes:progress": "100%",
      "os-extended-snapshot-attributes:project_id": "20a68d6b7a124ae2b6b8a22046ee5966",
      "service_type": "EVS",
      "size": 1,
      "status": "available",
      "updated_at": "2018-06-06T10:58:47.349051",
      "volume_id": "f687bd70-37b3-4f00-a900-0ba1cfaa5196"
    }
  ],
  "snapshots_links": [
    {
      "href": "https://{endpoint}/v2/20a68d6b7a124ae2b6b8a22046ee5966/cloudsnapshots/detail?limit=1\u0026marker=fc05d5d7-7e99-42fb-b6f2-9ddd1b990e67",
      "rel": "next"
    }
  ]
}
```
### Error response example (HTTP 400)

```json
{
  "error": {
    "code": "XXX",
    "message": "XXXX"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
