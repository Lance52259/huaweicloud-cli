# UpdateYmls

This API is used to modify the parameter settings of a cluster.

- Service: CSS (CSS)
- API Version: v1
- Request: `POST /v1.0/{{project_id}}/clusters/{{cluster_id}}/ymls/update`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud CSS UpdateYmls/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CSS UpdateYmls/v1 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "edit": {
      "delete": {
        "elasticsearch": {
          "yml": "value"
        },
        "kibana": {
          "yml": "value"
        }
      },
      "modify": {
        "elasticsearch": {
          "yml": "value"
        },
        "kibana": {
          "yml": "value"
        }
      },
      "reset": {
        "elasticsearch": {
          "yml": "value"
        },
        "kibana": {
          "yml": "value"
        }
      }
    },
    "inst_type": "value"
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud CSS UpdateYmls/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
