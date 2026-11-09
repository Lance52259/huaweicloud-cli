# ChangeIsolatedFile

恢复已隔离文件。

- 云服务：HSS（HSS）
- 接口版本：v5
- 请求方式：`PUT /v5/{{project_id}}/event/isolated-file`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --region
    optional    string    header    Region ID
  --enterprise_project_id
    optional    string    query    主机所属的企业项目ID。
    开通企业项目功能后才需要配置企业项目。
    企业项目ID默认取值为“0”，表示默认企业项目。如果需要查询所有企业项目下的主机，请传参“all_granted_eps”。如果您只有某个企业项目的权限，则需要传递该企业项目ID，查询该企业项目下的主机，否则会因权限不足而报错。
  --data_list.[N].file_attr
    optional    string    body    **参数解释**：
    文件的系统属性（如读写权限、隐藏属性、执行权限等）
    **取值范围**：
    字符长度1-256位
  --data_list.[N].file_hash
    optional    string    body    **参数解释**：
    文件哈希
    **取值范围**：
    字符长度1-256位
  --data_list.[N].file_path
    optional    string    body    **参数解释**：
    文件路径
    **取值范围**：
    字符长度1-256位
  --data_list.[N].host_id
    optional    string    body    **参数解释**：
    服务器（主机）的唯一标识ID
    **取值范围**：
    字符长度1-64位
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud HSS ChangeIsolatedFile --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HSS ChangeIsolatedFile --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "data_list": [
      {
        "file_attr": "33261",
        "file_hash": "4845dbb7c2e3e064d88d844cd23883703b02c31dbc7be8cfee84e291eca5cb7e",
        "file_path": "/root",
        "host_id": "string"
      }
    ]
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "enterprise_project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud HSS ChangeIsolatedFile --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
