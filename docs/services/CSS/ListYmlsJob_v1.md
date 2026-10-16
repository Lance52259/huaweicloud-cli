# ListYmlsJob

该接口可获取参数配置的任务操作列表。

- 云服务：CSS（CSS）
- 接口版本：v1
- 请求方式：`GET /v1.0/{{project_id}}/clusters/{{cluster_id}}/ymls/joblists`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    指定查询集群ID。
  --limit
    optional    integer    query    指定查询个数，默认值为10，即一次查询10个任务信息。
  --offset
    optional    integer    query    指定查询起始值，默认值为1，即从第1个任务开始查询。
```

## 请求示例

```bash
hcloud CSS ListYmlsJob/v1 --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  configList.[N].id
    string    操作ID
  configList.[N].clusterId
    string    集群ID。
  configList.[N].createAt
    string    创建时间。格式：Unix时间戳格式。
  configList.[N].status
    string    任务执行状态。
    - true: 执行成功。
    - false: 执行失败。
  configList.[N].finishedAt
    string    结束时间，当创建未结束时结束时间为null。格式：Unix时间戳格式。
  configList.[N].modifyDeleteReset
    string    修改参数配置记录。
  configList.[N].failedMsg
    string    返回错误信息。当状态为success时该参数为null。
  configList.[N].instType
    string    **参数解释**：
    节点类型。
    **取值范围**：
    不涉及
  totalSize
    integer    **参数解释**：
    配置任务数量。
    **取值范围**：
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "configList": [
    {
      "clusterId": "4213d908-f5dc-4633-8401-cfd7175fca0c",
      "createAt": 1633658735000,
      "failedMsg": "",
      "finishedAt": null,
      "id": "7ed7258a-60a8-46fe-8814-52819d491b80",
      "modifyDeleteReset": "{\"modify\":{\"elasticsearch.yml\":{\"thread_pool.force_merge.size\":\"1\"}}}",
      "status": "success"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
