# CreateSlowLogDownload

创建慢日志下载信息

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/slow-log/download`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言
  --instance_id
    required    string    path    **参数解释**:
    实例ID，此参数是用户创建实例的唯一标识。
    **约束限制**:
    不涉及。
    **取值范围**:
    只能由英文字母、数字组成，且长度为36个字符。
    **默认取值**:
    不涉及。
```

## 请求示例

```bash
hcloud GaussDBforopenGauss CreateSlowLogDownload --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

```text
  list.[N].id
    string    慢日志ID
  list.[N].instance_id
    string    实例ID
  list.[N].node_id
    string    节点ID
  list.[N].workflow_id
    string    工作流ID
  list.[N].file_name
    string    文件名
  list.[N].file_size
    string    文件大小, 单位：Byte
  list.[N].file_link
    string    文件下载链接
  list.[N].bucket_name
    string    桶名称
  list.[N].created_at
    integer    创建时间
  list.[N].updated_at
    integer    更新时间
  list.[N].version
    string    版本
  list.[N].status
    string    状态
  list.[N].message
    string    消息
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "list": [
    {
      "bucket_name": null,
      "created_at": 1692758611782,
      "file_link": "***",
      "file_name": "c7025305deb34ae9af1be94f698e7949_slowlog_download__9d8c79cc41074452977a564b335220f5no1420230823024331782",
      "file_size": "719.0",
      "id": "64d7bad3-6665-4590-baa2-eb5394e49625",
      "instance_id": "9b2f4cc6cd584c67bc179a2bfbb37f90in14",
      "message": null,
      "node_id": "9d8c79cc41074452977a564b335220f5no14",
      "status": "EXPORTING",
      "updated_at": 1692758611782,
      "version": null,
      "workflow_id": "7d77153c12dde-4f3c-a333-7d30503267f2"
    },
    {
      "bucket_name": null,
      "created_at": 1692758611727,
      "file_link": "***",
      "file_name": "c7025305deb34ae9af1be94f698e7949_slowlog_download__9d03b0a73ebd415eb2f692862f326cb7no1420230823024331727",
      "file_size": "719.0",
      "id": "4712c3b1-d26a-49d4-9652-211d6ac106c5",
      "instance_id": "9b2f4cc6cd584c67bc179a2bfbb37f90in14",
      "message": null,
      "node_id": "9d03b0a73ebd415eb2f692862f326cb7no14",
      "status": "EXPORTING",
      "updated_at": 1692758611727,
      "version": null,
      "workflow_id": "7d77153c12dde-4805-bd0b-d70c803a873a"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
