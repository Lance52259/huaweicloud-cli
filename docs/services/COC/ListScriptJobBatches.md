# ListScriptJobBatches

查询：批次列表
返回：批次index、批次标签

- 云服务：COC（COC）
- 接口版本：v1
- 请求方式：`GET /v1/job/script/orders/{{execute_uuid}}/batches`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    optional    string    header    国际化标记，zh-cn表示中文，en-us或不传表示英文
  --x-project-id
    optional    string    header    项目ID，一个项目对应一个region
  --x-user-profile
    optional    string    header    IAM5.0用户信息
  --execute_uuid
    required    string    path    脚本工单的执行Id，取自executeJobScript和ListJobScriptOrders返回体中
```

## 请求示例

1. 执行 `hcloud COC ListScriptJobBatches --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud COC ListScriptJobBatches --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "execute_uuid": "value"
  }
}
```

```bash
hcloud COC ListScriptJobBatches --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.[N].batch_index
    integer    批次索引，从1开始
  data.[N].total_instances
    integer    批次内实例节点数量
  data.[N].rotation_strategy
    string    暂停继续策略
  data.[N].properties
    string    批次标签：
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": [
    {
      "batch_index": 1,
      "rotation_strategy": "CONTINUE",
      "total_instances": 1
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
