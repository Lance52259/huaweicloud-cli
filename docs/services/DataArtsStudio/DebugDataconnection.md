# DebugDataconnection

测试创建数据连接

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/data-connections/validation`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workspace
    required    string    header    工作空间id
  --dw_config
    required    object    body    连接动态变化配置项，每种连接略有区别，建议在界面进行调试
  --dw_name
    required    string    body    数据连接名称
  --dw_type
    required    string    body    数据连接类型
  --agent_id
    optional    string    body    代理id（若使用代理连接则必填）
  --agent_name
    optional    string    body    代理名称id（若使用代理连接则必填）
  --description
    optional    string    body    连接描述信息
  --dw_category
    optional    string    body    标签信息
  --env_type
    optional    integer    body    0：开发模式 1：生产模式。默认为0
  --supportService
    optional    integer    body    1：cdm 2：数据架构 4:数据开发 8：数据质量 16：数据目录 32：数据安全 64：数据服务
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DataArtsStudio DebugDataconnection --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsStudio DebugDataconnection --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "agent_id": "string",
    "agent_name": "string",
    "description": "string",
    "dw_category": "string",
    "dw_config": {},
    "dw_name": "string",
    "dw_type": "string",
    "env_type": 0,
    "supportService": 0
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DataArtsStudio DebugDataconnection --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
