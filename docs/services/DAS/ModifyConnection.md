# ModifyConnection

修改实例连接

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/connections/{{connection_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --connection_id
    required    string    path    连接ID
  --is_save_password
    required    boolean    body    是否保存密码
  --password
    required    string    body    密码
  --username
    required    string    body    用户名
  --database_name
    optional    string    body    数据库名称
  --node_ids.[N]
    optional    array<string>    body    节点ID列表
  --port
    optional    integer    body    端口
  --remarks
    optional    string    body    备注
  --sql_record_flag
    optional    boolean    body    SQL记录开关
```

## 请求示例

1. 执行 `hcloud DAS ModifyConnection --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS ModifyConnection --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "database_name": "value",
    "is_save_password": true,
    "node_ids": [
      {}
    ],
    "password": "value",
    "port": 1,
    "remarks": "value",
    "sql_record_flag": true,
    "username": "value"
  },
  "path": {
    "connection_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DAS ModifyConnection --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
