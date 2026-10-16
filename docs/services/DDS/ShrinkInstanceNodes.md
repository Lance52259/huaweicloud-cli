# ShrinkInstanceNodes

删除实例的节点。

- 云服务：DDS（DDS）
- 接口版本：v3
- 请求方式：`DELETE /v3/{{project_id}}/instances/{{instance_id}}/nodes`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID，可以调用“[查询实例列表和详情](x-wc://file=zh-cn_topic_0000001369935045.xml)”接口获取。如果未申请实例，可以调用“[创建实例](x-wc://file=zh-cn_topic_0000001369734929.xml)”接口创建。
  --node_list.[N]
    optional    array<string>    body    指定删除节点的ID列表。
    - num与node_list必须有一个字段传值
    - 如果num与node_list同时传值时，则以node_list的值为主
    - 删除的节点角色不能是Primary
    - 如果是多AZ实例，请确保删除节点后，每个AZ至少保留一个节点
  --num
    optional    integer    body    删除的节点数量。
```

## 请求示例

1. 执行 `hcloud DDS ShrinkInstanceNodes --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DDS ShrinkInstanceNodes --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "node_list": [
      {}
    ],
    "num": 1
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DDS ShrinkInstanceNodes --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

```text
  job_id
    string    任务ID，仅按需实例返回该参数。
  order_id
    string    订单ID，仅包周期实例返回该参数。
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "job_id": "6ad4eb1f-73bd-4876-aa31-aa9a1e41c4bc"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
