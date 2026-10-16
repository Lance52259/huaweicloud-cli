# ShowImageServer

查询指定的镜像实例当前这个接口的查询数据和list查询的一致。

- 云服务：WorkspaceApp（WorkspaceApp）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/image-servers/{{server_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --server_id
    required    string    path    镜像实例唯一标识。
```

## 请求示例

```bash
hcloud WorkspaceApp ShowImageServer --cli-profile=profileName --project_id=value --server_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    实例的唯一标识。
  name
    string    镜像实例名称。
  description
    string    描述。
  image_ref.id
    string    镜像源的唯一标识。
  image_ref.image_type
    string    镜像源的镜像类型:
    * `gold` - 云市场镜像
    * `public` - 公共镜像
    * `private` - 私有镜像
    * `shared` - 共享镜像
    * `other` - 其他
  image_ref.spce_code
    string    镜像源的规格编码，对于`gold`镜像类型，这个值是的必须项。
  image_ref.product_id
    string    镜像源的产品ID，对于`gold`镜像类型，这个值是的必须项。
  server_group_id
    string    APS服务器组ID。
  app_group_id
    string    应用组ID。
  server_id
    string    APS实例ID。
  instance_id
    string    ECS服务器ID。
  image_id
    string    镜像产物唯一标识。
  status
    string    镜像实例的状态:
    * 'CREATING' - 实例创建中
    * 'ACTIVE' - 实例正常运行
    * 'BUILDING' - 镜像创建中
    * 'BUILT' - 镜像任务结束
    * 'ERROR' - 实例处于异常
    * 'DELETING' - 实例删除中
    * 'NULL' - 未设置
  authorize_accounts.[N].account
    string    用户(组)。
  authorize_accounts.[N].account_type
    string    用户类型：
    * `USER` - 用户
    * `USER_GROUP` - 用户组
  authorize_accounts.[N].domain
    string    域名称。
  create_time
    string    镜像实例创建时间。
  update_time
    string    更新时间。
  enterprise_project_id
    string    企业项目ID,仅企业项目需配置(字段为空或者0表示使用默认default企业项目)。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "app_group_id": "xxx-xxx-xxx-xx",
  "authorize_accounts": [
    {
      "account": "zhangsan***@test.com",
      "account_type": "USER_GROUP",
      "domain": "siv.***.huawei.com"
    }
  ],
  "create_time": "2022-03-07T10:40:43.858Z",
  "description": "测试镜像实例。",
  "enterprise_project_id": "xxx-xxx-xx-x-x-xx",
  "id": "222xx-xxxsdfsadf-xxx",
  "image_id": "xxx-xxx-xxx-xx",
  "image_ref": {
    "id": "1",
    "image_type": "private",
    "product_id": "00301-1238008-0--0",
    "spce_code": "78b3e72878a81a9b3bfd2b3c912c0f58"
  },
  "instance_id": "cc5279d6-xxxx-xx-xxx-b87a97cf02af",
  "name": "测试镜像实例",
  "server_group_id": "xxx-xxx-xxx-xx",
  "server_id": "xxx-xxx-xxx-xx",
  "status": "BUILDING",
  "update_time": "2022-03-07T10:40:43.858Z"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
