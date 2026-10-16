# ShowIpdThirdPartyAssociated

需要获取IPD项目下工作项对应的外部链接列表时，可调用此接口，用户可以通过项目ID和工作项ID查询该工作项关联的所有外部链接。

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`GET /v2/projects/{{project_id}}/issues/{{issue_id}}/associate-third-party`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --issue_id
    required    string    path    工作项唯一ID。可以通过查询工作项列表或者查询树状工作项获取，响应消息体中的ID字段的值就是工作项ID。
```

## 请求示例

```bash
hcloud ProjectMan ShowIpdThirdPartyAssociated --cli-profile=profileName --project_id=value --issue_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    响应状态。
  message
    string    查询失败的原因。
  result.data.result.[N].domain_id
    string    工作项归属项目的项目空间ID。
  result.data.result.[N].id
    string    新关联外部链接时会创建一条数据，该数据的唯一标识ID，可以在查询外部链接接口以及关联外部链接接口响应体中找到。
  result.data.result.[N].created_date
    string    工作项下关联外部链接的创建时间。
  result.data.result.[N].created_by
    string    工作项下关联外部链接的创建人。
  result.data.result.[N].title
    string    工作项下关联外部链接的名称。
  result.data.result.[N].url
    string    工作项下关联外部链接的地址。
  result.data.page.page
    string    当前页
  result.data.page.size
    string    每页条数
  result.data.page.count
    string    数据总数
  result.count
    string    工作项关联外部链接总数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "message": null,
  "result": {
    "count": 3,
    "data": {
      "page": {
        "count": 3,
        "page": 1,
        "size": 200
      },
      "result": [
        {
          "created_by": "op_svc_projectman_ccms_52fd0607",
          "created_date": "2025-11-26T17:12:48Z",
          "domain_id": "1174316100266926080",
          "id": "1200488524084838400",
          "title": "测试11321",
          "url": "https"
        },
        {
          "created_by": "devcloud_devcloud_s_01",
          "created_date": "2025-11-26T17:02:19Z",
          "domain_id": "1174316100266926080",
          "id": "1200485886706094081",
          "title": "测试beta",
          "url": "https"
        },
        {
          "created_by": "op_svc_projectman_ccms_52fd0607",
          "created_date": "2025-11-26T16:27:37Z",
          "domain_id": "1174316100266926080",
          "id": "1200477155000221697",
          "title": "测试1",
          "url": "httpsurl"
        }
      ]
    }
  },
  "status": "success"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "PM.02176410",
  "error_msg": "关联的工作项已不存在"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
