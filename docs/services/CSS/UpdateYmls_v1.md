# UpdateYmls

该接口用于修改参数配置。

- 云服务：CSS（CSS）
- 接口版本：v1
- 请求方式：`POST /v1.0/{{project_id}}/clusters/{{cluster_id}}/ymls/update`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    指定修改参数配置的集群ID。
  --edit.delete.elasticsearch.yml
    optional    object    body    **参数解释**：
    参数配置列表，值为需要修改的json数据，OpenSearch集群也使用此参数，即修改opensearch.yml时，这里也是填写elasticsearch.yml。
    **约束限制**：
    不涉及
  --edit.delete.kibana.yml
    optional    object    body    **参数解释**：
    参数配置列表，值为需要修改的json数据。OpenSearch集群也使用此参数，即修改opensearch_dashboards.yml时，这里也是填写kibana.yml。
    **约束限制**：
    不涉及
  --edit.modify.elasticsearch.yml
    optional    object    body    **参数解释**：
    参数配置列表，值为需要修改的json数据，OpenSearch集群也使用此参数，即修改opensearch.yml时，这里也是填写elasticsearch.yml。
    **约束限制**：
    不涉及
  --edit.modify.kibana.yml
    optional    object    body    **参数解释**：
    参数配置列表，值为需要修改的json数据。OpenSearch集群也使用此参数，即修改opensearch_dashboards.yml时，这里也是填写kibana.yml。
    **约束限制**：
    不涉及
  --edit.reset.elasticsearch.yml
    optional    object    body    **参数解释**：
    参数配置列表，值为需要修改的json数据，OpenSearch集群也使用此参数，即修改opensearch.yml时，这里也是填写elasticsearch.yml。
    **约束限制**：
    不涉及
  --edit.reset.kibana.yml
    optional    object    body    **参数解释**：
    参数配置列表，值为需要修改的json数据。OpenSearch集群也使用此参数，即修改opensearch_dashboards.yml时，这里也是填写kibana.yml。
    **约束限制**：
    不涉及
  --inst_type
    optional    string    body    **参数解释**：
    节点类型。
    **约束限制**：
    KooSearch集群涉及不同类型的节点，其他类型集群不涉及。
    **取值范围**：
    - kos: KooSearch的搜索中控节点
    - kos-doc: KooSearch的文档解析节点
    **默认取值**：
    不涉及
```

## 请求示例

1. 执行 `hcloud CSS UpdateYmls/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CSS UpdateYmls/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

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

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  acknowledged
    boolean    修改是否成功。
    - true: 修改成功。
    - false: 修改失败。
  externalMessage
    string    错误信息描述。当acknowledged为true时，该字段返回null。
  httpErrorResponse
    string    HTTP错误信息。默认为null。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "acknowledged": true,
  "externalMessage": null,
  "httpErrorResponse": null
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
