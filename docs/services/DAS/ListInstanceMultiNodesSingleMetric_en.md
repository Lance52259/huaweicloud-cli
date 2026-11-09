# ListInstanceMultiNodesSingleMetric

Obtaining Data of a Single Indicator on Multiple Nodes

- Service: DAS (DAS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/multi-nodes/single-metric`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language
  --end_at
    required    integer    body    End time, which is in the format of unix_timestamp. The unit is millisecond.
  --instance_infos.[N].datastore_type
    required    string    body    Database type
  --instance_infos.[N].node_infos.[N].instance_id
    required    string    body    instance id
  --instance_infos.[N].node_infos.[N].node_ids.[N]
    required    array<string>    body    node id list
  --metric_name
    required    string    body    metric name
  --start_at
    required    integer    body    Start time, which is in the format of unix_timestamp. The unit is millisecond.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DAS ListInstanceMultiNodesSingleMetric --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DAS ListInstanceMultiNodesSingleMetric --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "end_at": 1736403967049,
    "instance_infos": [
      {
        "datastore_type": "mysql",
        "node_infos": [
          {
            "instance_id": "5c59fa7d6f09456b947f32922f9aeda1in01",
            "node_ids": [
              {}
            ]
          }
        ]
      }
    ],
    "metric_name": "mem_usage",
    "start_at": 1736402167049
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DAS ListInstanceMultiNodesSingleMetric --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  metric_name
    string    metric name
  unit
    string    unit
  metrics.[N].instance_id
    string    instance id
  metrics.[N].node_id
    string    node id
  metrics.[N].series.[N]
    array<number>    metric
  metrics.[N].timestamps.[N]
    array<integer>    Timestamp
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "metric_name": "mem_usage",
  "metrics": [
    {
      "instance_id": "5c59fa7d6f09456b947f32922f9aeda1in01",
      "node_id": "09ab88b8a12340569ac056af284011d9no01",
      "series": [
        54.2,
        54.18,
        54.13,
        54.1,
        54.13,
        54.15,
        54.2,
        54.17,
        54.13,
        54.18,
        54.17,
        54.27,
        54.15,
        54.1,
        54.2,
        54.2,
        54.22,
        54.17,
        54.15,
        54.17,
        54.18,
        54.17,
        54.2,
        54.18,
        54.23,
        54.17,
        54.13,
        54.1
      ],
      "timestamps": [
        1736402220,
        1736402280,
        1736402340,
        1736402400,
        1736402460,
        1736402520,
        1736402580,
        1736402640,
        1736402700,
        1736402760,
        1736402820,
        1736402880,
        1736402940,
        1736403000,
        1736403060,
        1736403120,
        1736403180,
        1736403240,
        1736403300,
        1736403360,
        1736403420,
        1736403480,
        1736403540,
        1736403600,
        1736403660,
        1736403720,
        1736403780,
        1736403840
      ]
    }
  ],
  "unit": "%"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
