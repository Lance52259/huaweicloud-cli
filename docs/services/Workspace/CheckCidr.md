# CheckCidr

该接口用于校验租户网段是否冲突,返回冲突网段列表

- 云服务：Workspace（Workspace）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/check-cidr`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --availability_zone
    optional    string    body    开通服务资源使用的可用分区。
  --tenant_cidrs.[N]
    optional    array<string>    body    租户网段
```

## 请求示例

1. 执行 `hcloud Workspace CheckCidr --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Workspace CheckCidr --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "availability_zone": "value",
    "tenant_cidrs": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud Workspace CheckCidr --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  manage_cidrs.[N]
    array<string>    规划的冲突网段
  conflict_cidrs.[N]
    array<string>    租户网段与冲突网段的重叠部分
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "conflict_cidrs": [
    "215.128.0.0/11"
  ],
  "manage_cidrs": [
    "215.0.0.0/11"
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
