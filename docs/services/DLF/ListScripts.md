# ListScripts

查询脚本列表

- 云服务：DLF（DLF）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/scripts`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    optional    string    header    工作空间id
```

## 请求示例

```bash
hcloud DLF ListScripts --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    -
  scripts.[N].name
    string    -
  scripts.[N].type
    string    脚本类型
  scripts.[N].directory
    string    脚本关联的目录
  scripts.[N].content
    string    脚本内容
  scripts.[N].connectionName
    string    脚本关联的连接名称
  scripts.[N].database
    string    脚本执行所在的数据库
  scripts.[N].queueName
    string    脚本关联的DLI队列名称
  scripts.[N].configuration
    string    脚本的配置项参数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
