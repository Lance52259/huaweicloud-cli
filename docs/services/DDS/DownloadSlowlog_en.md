# DownloadSlowlog

This API is used to obtain links for downloading slow query logs.

- Service: DDS (DDS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/slowlog-download`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Specifies the instance ID, which can be obtained by calling the API for querying instances and details. If you do not have an instance, you can call the API used for creating an instance.
  --file_name_list.[N]
    optional    array<string>    body    - Specifies the list of the names of the files to be downloaded.
  --node_id_list.[N]
    optional    array<string>    body    Specifies the node ID list. If this parameter is left blank, all nodes in the instance can be queried.
    Nodes that can be queried:
    - Shard nodes in a cluster.
    - All nodes in a replica set or single node instance.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DDS DownloadSlowlog --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DDS DownloadSlowlog --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "file_name_list": [
      {}
    ],
    "node_id_list": [
      {}
    ]
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DDS DownloadSlowlog --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  list.[N].node_name
    string    Indicates the node name.
  list.[N].file_name
    string    Indicates the name of the generated file for downloading slow query logs.
  list.[N].status
    string    Indicates the status of the current link.
    - SUCCESS: The download link has been generated.
    - EXPORTING: A file is being generated and the download link is to be prepared.
    - FAILED: Log files fail to be prepared.
  list.[N].file_size
    string    Indicates the file size in KB.
  list.[N].file_link
    string    Indicates the download link.
    The download link is valid within 15 minutes after being updated. After the update time expires, the download link will be obtained again.
  list.[N].update_at
    integer    Indicates the update time.
  status
    string    Indicates the status of links for downloading slow query logs.
    - FINISH: The download link has been generated.
    - CREATING: A file is being generated and the download link is to be prepared.
    - FAILED: Log files fail to be prepared.
  count
    integer    Indicates the number of links for downloading slow query logs.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 1,
  "list": [
    {
      "file_link": "https://rdsbucket.xxxr.obs.cn-xianhz-1.myhuaweicloud.com:443/054bc9c1f680d55c1f36c006e5a9f67b_slowlog_download_20200515080614589?AWSAccessKeyId=1BQ38TBCQHAVQXBUMUTC\u0026Expires=1589530200\u0026response-cache-control=no-cache%2Cno-store\u0026Signature=Fgi4%2BLOJ9frAXyOkz5hRoW5O%2BUM%3D",
      "file_name": "054bc9f81e80d2201fccc00b92ad6ec0_ca327a60b3084fa79ce072d7299b905ano02_slowlog_20201117060412",
      "file_size": "0",
      "node_name": "dds-2a78_replica_node_3",
      "status": "SUCCESS",
      "update_at": 1605593100566
    }
  ],
  "status": "FINISH"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
