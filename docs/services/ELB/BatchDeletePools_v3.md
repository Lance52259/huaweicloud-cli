# BatchDeletePools

批量删除后端服务器组。

- 云服务：ELB（ELB）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/elb/pools/batch-delete`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --pools.[N]
    required    array<string>    body    待删除的后端服务器组id列表。
```

## 请求示例

1. 执行 `hcloud ELB BatchDeletePools/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ELB BatchDeletePools/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "pools": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud ELB BatchDeletePools/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    **参数解释**：请求ID。
    
    **取值范围**：由数字、小写字母和中划线（-）组成的字符串，自动生成。
  pools.[N].id
    string    被删除的后端服务器组id。
  pools.[N].ret_status
    string    对应id的后端服务器组删除后的结果，not found表示后端服务器组不存在，successful表示删除成功
  pools.[N].ret_code
    string    错误码，删除失败时返回此字段
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "pools": [
    {
      "id": "de3404aeb44f499893fb42a0b218a515",
      "ret_status": "successful"
    },
    {
      "id": "de3404aeb44f499893fb42a0b218a515",
      "ret_code": "ELB.9903",
      "ret_status": "not found"
    }
  ],
  "request_id": "98414965-856c-4be3-8a33-3e08432a222e"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
