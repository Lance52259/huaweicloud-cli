# AddAgentPath

对客户端新增备份路径，新增的路径不会校验是否存在。

- 云服务：CBR（CBR）
- 接口版本：v1
- 请求方式：`POST /v3/{{project_id}}/agents/{{agent_id}}/add-path`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --agent_id
    required    string    path    客户端ID
  --add_path.[N]
    required    array<string>    body    增加备份路径详情
  --exclude_path.[N].exclude_path_name.[N]
    optional    array<string>    body    排除目录列表
  --exclude_path.[N].path_name
    optional    string    body    备份目录
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CBR AddAgentPath --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CBR AddAgentPath --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "add_path": [
      {}
    ],
    "exclude_path": [
      {
        "exclude_path_name": [
          {}
        ],
        "path_name": "string"
      }
    ]
  },
  "path": {
    "agent_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CBR AddAgentPath --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  added.[N]
    array<string>    新添加成功的路径列表
  existed.[N]
    array<string>    已经存在的路径列表
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "added": [
    "/opt/backup",
    "/var/log"
  ],
  "existed": [
    "/tmp/backup"
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
