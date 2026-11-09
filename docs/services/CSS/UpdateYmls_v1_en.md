# UpdateYmls

This API is used to modify the parameter settings of a cluster.

- Service: CSS (CSS)
- API Version: v1
- Request: `POST /v1.0/{{project_id}}/clusters/{{cluster_id}}/ymls/update`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    ID of the cluster whose parameter settings you want to be modify.
  --edit.delete.elasticsearch.yml
    optional    object    body    **Parameter Explanation**：
    Parameter configuration list, whose value is the JSON data to be modified. This parameter is also used in the OpenSearch cluster. That is, when you modify the opensearch.yml file, you need to set this parameter to elasticsearch.yml.
    **Constraints and limitations**：
    Not involved
  --edit.delete.kibana.yml
    optional    object    body    **Parameter Explanation**：
    Parameter configuration list, where the value is the JSON data to be modified. This parameter is also used in the OpenSearch cluster. That is, when you modify the opensearch_dashboards.yml file, you should also set this parameter to kibana.yml.
    **Constraints and limitations**：
    Not involved
  --edit.delete.system.config
    optional    object    body    -
  --edit.modify.elasticsearch.yml
    optional    object    body    **Parameter Explanation**：
    Parameter configuration list, whose value is the JSON data to be modified. This parameter is also used in the OpenSearch cluster. That is, when you modify the opensearch.yml file, you need to set this parameter to elasticsearch.yml.
    **Constraints and limitations**：
    Not involved
  --edit.modify.kibana.yml
    optional    object    body    **Parameter Explanation**：
    Parameter configuration list, where the value is the JSON data to be modified. This parameter is also used in the OpenSearch cluster. That is, when you modify the opensearch_dashboards.yml file, you should also set this parameter to kibana.yml.
    **Constraints and limitations**：
    Not involved
  --edit.modify.system.config
    optional    object    body    -
  --edit.reset.elasticsearch.yml
    optional    object    body    **Parameter Explanation**：
    Parameter configuration list, whose value is the JSON data to be modified. This parameter is also used in the OpenSearch cluster. That is, when you modify the opensearch.yml file, you need to set this parameter to elasticsearch.yml.
    **Constraints and limitations**：
    Not involved
  --edit.reset.kibana.yml
    optional    object    body    **Parameter Explanation**：
    Parameter configuration list, where the value is the JSON data to be modified. This parameter is also used in the OpenSearch cluster. That is, when you modify the opensearch_dashboards.yml file, you should also set this parameter to kibana.yml.
    **Constraints and limitations**：
    Not involved
  --edit.reset.system.config
    optional    object    body    -
  --inst_type
    optional    string    body    **Parameter Explanation**：
    Node type。
    **Constraints and limitations**：
    KooSearch clusters involve different types of nodes, while other types of clusters do not.
    **Value Range**：
    - kos: KooSearch search control node
    - kos-doc: KooSearch document parsing node
    **Default Value**：
    Not involved
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CSS UpdateYmls/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CSS UpdateYmls/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "edit": {
      "delete": {
        "elasticsearch": {
          "yml": {
            "thread_pool.force_merge.size": "2"
          }
        },
        "kibana": {
          "yml": {
            "server.basePath": "/test"
          }
        },
        "system": {
          "config": {}
        }
      },
      "modify": {
        "elasticsearch": {
          "yml": {
            "thread_pool.force_merge.size": "2"
          }
        },
        "kibana": {
          "yml": {
            "server.basePath": "/test"
          }
        },
        "system": {
          "config": {}
        }
      },
      "reset": {
        "elasticsearch": {
          "yml": {
            "thread_pool.force_merge.size": "2"
          }
        },
        "kibana": {
          "yml": {
            "server.basePath": "/test"
          }
        },
        "system": {
          "config": {}
        }
      }
    },
    "inst_type": "kos"
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CSS UpdateYmls/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  acknowledged
    boolean    Whether the modification is successful.
    - **true**: The modification succeeded.
    - **false**: The modification failed.
  externalMessage
    string    Error message. If **acknowledged** was set to **true**, **null** is returned for this field.
  httpErrorResponse
    string    HTTP error information. The default value is **null**.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "acknowledged": true,
  "externalMessage": null,
  "httpErrorResponse": null
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
