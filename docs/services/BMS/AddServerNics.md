# AddServerNics

裸金属服务器绑定弹性网卡

- 云服务：BMS（BMS）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/baremetalservers/{{server_id}}/nics`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --server_id
    required    string    path    -
  --nics.[N].subnet_id
    required    string    body    网卡的子网ID
  --nics.[N].ip_address
    optional    string    body    -
  --nics.[N].security_groups.[N].id
    optional    string    body    安全组ID，UUID格式。
```

## 请求示例

1. 执行 `hcloud BMS AddServerNics --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud BMS AddServerNics --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "nics": [
      {
        "ip_address": "value",
        "security_groups": [
          {
            "id": "value"
          }
        ],
        "subnet_id": "value"
      }
    ]
  },
  "path": {
    "project_id": "value",
    "server_id": "value"
  }
}
```

```bash
hcloud BMS AddServerNics --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    提交任务成功后返回的任务ID，用户可以使用该ID对任务执行情况进行查询
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
