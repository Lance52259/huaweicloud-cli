# UpdateScript

修改脚本内容

- 云服务：DLF（DLF）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/scripts/{{script_name}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud DLF UpdateScript --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DLF UpdateScript --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "configuration": "string",
    "connectionName": "string",
    "content": "string",
    "database": "string",
    "directory": "string",
    "name": "string",
    "queueName": "string",
    "type": "FlinkSQL"
  },
  "path": {
    "project_id": "value",
    "script_name": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DLF UpdateScript --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
