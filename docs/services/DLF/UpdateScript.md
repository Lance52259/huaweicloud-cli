# UpdateScript

修改脚本内容

- 云服务：DLF（DLF）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/scripts/{{script_name}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    optional    string    header    工作空间id
  --script_name
    required    string    path    -
  --configuration
    optional    string    body    脚本的配置项参数
  --connectionName
    optional    string    body    脚本关联的连接名称
  --content
    optional    string    body    脚本内容
  --database
    optional    string    body    脚本执行所在的数据库
  --directory
    optional    string    body    脚本关联的目录
  --name
    optional    string    body    -
  --queueName
    optional    string    body    脚本关联的DLI队列名称
  --type
    optional    string    body    脚本类型
```

## 请求示例

1. 执行 `hcloud DLF UpdateScript --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DLF UpdateScript --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "configuration": "value",
    "connectionName": "value",
    "content": "value",
    "database": "value",
    "directory": "value",
    "name": "value",
    "queueName": "value",
    "type": "value"
  },
  "path": {
    "project_id": "value",
    "script_name": "value"
  }
}
```

```bash
hcloud DLF UpdateScript --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
