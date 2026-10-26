# ListCorpConfigInfo

配置加载顺序： 查询企业级配置--> 查不到则赋默认阿波罗配置--> 阿波罗没有则不返回。

- 云服务：WorkspaceApp（WorkspaceApp）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/bundles/batch-query-config-info`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --items.[N]
    required    array<string>    body    查询企业配置请求的key。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud WorkspaceApp ListCorpConfigInfo --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud WorkspaceApp ListCorpConfigInfo --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "items": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud WorkspaceApp ListCorpConfigInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  config_infos.[N].config_key
    string    查询的配置configKey。
  config_infos.[N].config_value
    string    根据configKey查到的configValue。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "config_infos": [
    {
      "config_key": "165454xx5845",
      "config_value": "165454xx5845"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
