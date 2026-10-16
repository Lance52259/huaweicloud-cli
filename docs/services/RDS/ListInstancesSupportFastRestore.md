# ListInstancesSupportFastRestore

批量获取实例是否能在库表恢复时使用极速恢复。

- 调用接口前，您需要了解API 认证鉴权。

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/fast-restore`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言
  --instance_ids.[N]
    required    array<string>    body    实例id列表。
  --restore_time
    required    string    body    要恢复的时间点，格式为“yyyy-mm-ddThh:mm:ssZ”。
    其中，T指某个时间的开始；Z指时区偏移量，例如北京时间偏移显示为+0800。
```

## 请求示例

1. 执行 `hcloud RDS ListInstancesSupportFastRestore --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RDS ListInstancesSupportFastRestore --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "instance_ids": [
      {}
    ],
    "restore_time": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud RDS ListInstancesSupportFastRestore --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "support_fast_restore_list": [
    {
      "instance_id": "14fc6c06d7e842829ee91d11c6b88b3ain01",
      "is_support_fast_database_restore": true,
      "is_support_fast_table_restore": true
    }
  ]
}
```
### 错误响应示例（HTTP default）

```json
{
  "error_code": "DBS.200022",
  "error_msg": "实例名称已存在。"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
