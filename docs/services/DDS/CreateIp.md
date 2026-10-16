# CreateIp

创建集群的Shard/Config IP

- 云服务：DDS（DDS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/create-ip`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID，可以调用“查询实例列表和详情”接口获取。如果未申请实例，可以调用“创建实例”接口创建。
  --password
    required    string    body    打开集群开关设置的密码。
    注意：该密码暂不支持修改，请谨慎操作。
  --type
    required    string    body    待打开IP开关的对象类型。
    - 扩容shard组时，取值为“shard”。
    - 扩容config组时，取值为“config”。
  --target_id
    optional    string    body    Shard组ID
    注意：
      1. 第一次添加Shard/Config IP时，该参数不传。
      2. 对于已经添加过Shard IP的实例，需要传入该参数为新扩容的Shard组添加IP。
```

## 请求示例

1. 执行 `hcloud DDS CreateIp --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DDS CreateIp --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "password": "value",
    "target_id": "value",
    "type": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DDS CreateIp --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
