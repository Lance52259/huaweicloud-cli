# ShowCertsDetail

该接口用于查询证书文件信息。

- 云服务：CSS（CSS）
- 接口版本：v1
- 请求方式：`GET /v1.0/{{project_id}}/clusters/{{cluster_id}}/certs/{{cert_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cert_id
    required    string    path    指定查询的证书文件ID。
  --cluster_id
    required    string    path    指定待查询的集群ID。
```

## 请求示例

```bash
hcloud CSS ShowCertsDetail/v1 --cli-profile=profileName --project_id=value --cert_id=value --cluster_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    证书id。
  fileName
    string    证书名称。
  fileLocation
    string    证书路径。
  status
    string    证书状态。
  updateAt
    string    证书上传时间。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "fileLocation": "/rds/datastore/logstash/vx.xx.xx/package/logstash-x.xx.xx/extend/custom_certs/",
  "fileName": "ab.txt",
  "id": "636b6718-b8ae-4eb9-bf70-5fed8aa52181",
  "status": "available",
  "updateAt": "2023-06-20T01:15:30"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
