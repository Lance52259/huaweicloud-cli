# AssociateIpdThirdParty

需要给IPD项目下的工作项关联外部链接时，可调用此接口，用户可以通过项目ID和工作项ID，传入需要绑定的外部链接的名称和地址，给该工作项关联外部链接。

- 云服务：ProjectMan（ProjectMan）
- 接口版本：v4
- 请求方式：`POST /v2/projects/{{project_id}}/issues/{{issue_id}}/associate-third-party`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --issue_id
    required    string    path    工作项唯一ID。可以通过查询工作项列表或者查询树状工作项获取，响应消息体中的ID字段的值就是工作项ID。
  --title
    required    string    body    工作项下对应的外部链接的名称。
  --url
    required    string    body    工作项下对应外部链接的地址。
```

## 请求示例

```bash
hcloud ProjectMan AssociateIpdThirdParty --cli-profile=profileName --project_id=value --issue_id=value --title=value --url=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    响应状态。
  message
    string    关联失败的原因。
  result.fail.[N].tenant_id
    string    租户唯一标识ID。
  result.fail.[N].title
    string    工作项下关联外部链接的名称。
  result.fail.[N].type
    string    外部链接的类别。
  result.fail.[N].modified_date
    string    工作项下关联外部链接的修改时间。
  result.fail.[N].created_by
    string    工作项下关联外部链接的创建人。
  result.fail.[N].url
    string    工作项下关联外部链接的地址。
  result.fail.[N].domain_id
    string    租户下项目唯一标识ID。
  result.fail.[N].workitem_id
    string    工作项实例对应的唯一标识ID。
  result.fail.[N].modified_by
    string    工作项下关联外部链接的修改人。
  result.fail.[N].operation_id
    string    外部链接操作项ID。
  result.fail.[N].id
    string    新关联外部链接时会创建一条数据，该数据的唯一标识ID，可以在查询外部链接接口以及关联外部链接接口响应体中找到。
  result.fail.[N].created_date
    string    工作项下关联外部链接的创建时间。
  result.fail.[N].state
    string    外部链接的生命周期。
  result.fail.[N].category
    string    外部链接的类型。
  result.fail.[N].region
    string    区域 。
  result.success.[N].tenant_id
    string    租户唯一标识ID。
  result.success.[N].title
    string    工作项下关联外部链接的名称。
  result.success.[N].type
    string    外部链接的类别。
  result.success.[N].modified_date
    string    工作项下关联外部链接的修改时间。
  result.success.[N].created_by
    string    工作项下关联外部链接的创建人。
  result.success.[N].url
    string    工作项下关联外部链接的地址。
  result.success.[N].domain_id
    string    租户下项目唯一标识ID。
  result.success.[N].workitem_id
    string    工作项实例对应的唯一标识ID。
  result.success.[N].modified_by
    string    工作项下关联外部链接的修改人。
  result.success.[N].operation_id
    string    外部链接操作项ID。
  result.success.[N].id
    string    新关联外部链接时会创建一条数据，该数据的唯一标识ID，可以在查询外部链接接口以及关联外部链接接口响应体中找到。
  result.success.[N].created_date
    string    工作项下关联外部链接的创建时间。
  result.success.[N].state
    string    外部链接的生命周期。
  result.success.[N].category
    string    外部链接的类型。
  result.success.[N].region
    string    区域 。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "message": "",
  "result": {
    "category": "third_party",
    "created_by": "devcloud_devcloud_s_01",
    "created_date": "2025-11-19T15:47:15+0800",
    "domain_id": "1174316100266926080",
    "id": "1197930280732753921",
    "modified_by": "devcloud_devcloud_s_01",
    "modified_date": "2025-11-19T15:47:15+0800",
    "operation_id": "c1759fc4-6f4f-4320-9aa1-ec6a9396ff9d",
    "region": "region",
    "state": "正在工作",
    "tenant_id": "4e919d73499648e3b0292cd3cbef806a",
    "title": "测试",
    "type": "third_party",
    "url": "https",
    "workitem_id": "1192478008741236736"
  },
  "status": "success"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "PM.02171202",
  "error_msg": "关联工作项类型参数错误"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
