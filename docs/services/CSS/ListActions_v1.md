# ListActions

该接口用于查询操作记录。

- 云服务：CSS（CSS）
- 接口版本：v1
- 请求方式：`GET /v1.0/{{project_id}}/clusters/{{cluster_id}}/lgsconf/listactions`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    required    string    path    指定查询集群ID。
  --limit
    optional    string    query    指定查询个数，默认值为10。
  --offset
    optional    string    query    指定查询起始值，默认值为0。
```

## 请求示例

```bash
hcloud CSS ListActions/v1 --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  actions.[N].id
    string    操作记录id。
  actions.[N].actionType
    string    操作类型。
  actions.[N].confContent
    string    配置文件内容。
  actions.[N].status
    string    操作状态。
  actions.[N].updateAt
    string    更新时间，格式为ISO8601：CCYY-MM-DDThh:mm:ss。
  actions.[N].errorMsg
    string    错误信息。当操作状态为success时该字段为null。
  actions.[N].message
    string    内容。
  totalSize
    integer    操作记录总条数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "actions": [
    {
      "actionType": "stop",
      "confContent": "xxxxxxxx",
      "errorMsg": "xxxxxxxx",
      "id": "e487cb83-1b30-435d-a11a-def463bbe9aa",
      "message": {
        "confNames": "conf1",
        "keepAlive": "0"
      },
      "status": "success",
      "updateAt": "2021-09-29T02:44:44"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
