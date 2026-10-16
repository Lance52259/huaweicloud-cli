# BatchDeleteInstanceIpRule

批量删除高防实例IP的转发规则

- 云服务：AAD（AAD）
- 接口版本：v1
- 请求方式：`POST /v1/aad/instances/{{instance_id}}/{{ip}}/rules/batch-delete`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --instance_id
    required    string    path    实例Id
  --ip
    required    string    path    单个 IP
  --ids.[N]
    optional    array<string>    body    id
```

## 请求示例

1. 执行 `hcloud AAD BatchDeleteInstanceIpRule/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AAD BatchDeleteInstanceIpRule/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "ids": [
      {}
    ]
  },
  "path": {
    "instance_id": "value",
    "ip": "value"
  }
}
```

```bash
hcloud AAD BatchDeleteInstanceIpRule/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  success_num
    integer    数量
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "success_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
