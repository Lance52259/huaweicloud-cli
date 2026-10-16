# ListContainerNetworkPolicy

查询容器集群网络的策略列表。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/container-network/{{cluster_id}}/policy`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    集群id
  --limit
    required    integer    query    **参数解释**:
    每页显示个数
    **约束限制**:
    必填
    **取值范围**:
    取值10-200
    **默认取值**:
    10
  --offset
    required    integer    query    **参数解释**:
    偏移量：指定返回记录的开始位置
    **约束限制**:
    不涉及
    **取值范围**:
    最小值0，最大值2000000
    **默认取值**:
    不涉及
  --enterprise_project_id
    optional    string    query    **参数解释**:
    企业项目ID，用于过滤不同企业项目下的资产。获取方式请参见[获取企业项目ID](hss_02_0027.xml)。
    如需查询所有企业项目下的资产请传参“all_granted_eps”。
    **约束限制**:
    开通企业项目功能后才需要配置企业项目ID参数。
    **取值范围**:
    字符长度1-256位
    **默认取值**:
    0，表示默认企业项目（default）。
  --keyword
    optional    string    query    关键词
  --namespace
    optional    string    query    命名空间
```

## 请求示例

1. 执行 `hcloud HSS ListContainerNetworkPolicy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ListContainerNetworkPolicy --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value",
    "keyword": "value",
    "limit": 1,
    "namespace": "value",
    "offset": 1
  }
}
```

```bash
hcloud HSS ListContainerNetworkPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    总数
  data_list.[N].policy_id
    string    策略Id
  data_list.[N].name
    string    策略名称
  data_list.[N].namespace
    string    命名空间
  data_list.[N].policy_content
    object    网络策略内容
  data_list.[N].create_time
    string    创建时间
  data_list.[N].deploy_status
    boolean    **参数解释**:
    下发策略到cce成功与否
    **取值范围**:
    - true: 成功
    - false: 失败
  last_update_time
    integer    数据最近同步时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_list": [
    {
      "create_time": 1738342860000,
      "deploy_status": true,
      "name": "test",
      "namespace": "default",
      "policy_content": {
        "apiVersion": "networking.k8s.io/v1",
        "kind": "NetworkPolicy",
        "metadata": {
          "creationTimestamp": "2025-09-22T11:55:08Z",
          "generation": 1,
          "managedFields": [
            {
              "apiVersion": "networking.k8s.io/v1",
              "fieldsType": "FieldsV1",
              "fieldsV1": {
                "f:spec": {
                  "f:ingress": {},
                  "f:podSelector": {},
                  "f:policyTypes": {}
                }
              },
              "manager": "cfe-apiserver",
              "operation": "Update",
              "time": "2025-09-22T11:55:08Z"
            }
          ],
          "name": "test",
          "namespace": "default",
          "resourceVersion": "10592549",
          "uid": "af6b040e-0bb4-4456-8841-e3f032d9de69"
        },
        "spec": {
          "ingress": [
            {
              "from": [
                {
                  "namespaceSelector": {
                    "matchLabels": {
                      "project": "hss"
                    }
                  },
                  "podSelector": {}
                }
              ],
              "ports": [
                {
                  "port": 220,
                  "protocol": "TCP"
                }
              ]
            }
          ],
          "podSelector": {
            "matchLabels": {
              "app": "nginx01",
              "version": "v1"
            }
          },
          "policyTypes": [
            "Ingress"
          ]
        }
      },
      "policy_id": "af6b040e-0bb4-4456-8841-e3f032d9de69"
    }
  ],
  "last_update_time": 1757901008750,
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
