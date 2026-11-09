# UpdateYmls

该接口用于修改参数配置。

- 云服务：CSS（CSS）
- 接口版本：v1
- 请求方式：`POST /v1.0/{{project_id}}/clusters/{{cluster_id}}/ymls/update`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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
  --edit.delete.system.config
    optional    object    body    -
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
  --edit.modify.system.config
    optional    object    body    -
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
  --edit.reset.system.config
    optional    object    body    -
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

1. **获取操作参数JSON骨架**

执行 `hcloud CSS UpdateYmls/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CSS UpdateYmls/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CSS UpdateYmls/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
