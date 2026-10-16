# GetAppAuthApisInfo

查询APP的API认证信息。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/services/{{service_id}}/app-auth-apis`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --service_id
    required    string    path    服务ID
  --workspace_id
    optional    string    query    工作空间ID。[获取方法请参见[查询工作空间列表](ListWorkspace.xml)。](tag:hc)未创建工作空间时默认值为“0”，存在创建并使用的工作空间，以实际取值为准。
```

## 请求示例

```bash
hcloud ModelArts GetAppAuthApisInfo --cli-profile=profileName --project_id=value --service_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  apis.[N].api_id
    string    API编号。
  apis.[N].api_method
    string    请求方式包含GET、POST、PUT、DELETE、HEAD、PATCH、OPTIONS、ANY，固定返回ANY。
  apis.[N].api_name
    string    API名称。
  apis.[N].api_remark
    string    API描述。字符长度不超过255。
  apis.[N].auth_type
    string    API的认证方式。枚举值如下：
    - NONE：无认证
    - APP：APP认证
    - IAM：IAM认证
  apis.[N].predict_url
    string    预测地址。
  apis.[N].service_id
    string    服务编号。
  apis.[N].service_name
    string    服务名称。
  apis.[N].support_app_code
    boolean    是否支持APP CODE。
  count
    integer    查询数据个数。
  total_count
    integer    数据总量。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "apis": [
    {
      "api_id": "528087f0cfec48f7959db7834ee441cb",
      "api_method": "ANY",
      "api_name": "testNoneAuth",
      "api_remark": "string",
      "auth_type": "APP",
      "predict_url": "https://3565150c2e5c45d0989be40350dd80ed.apig.xxxxxx.com/test",
      "service_id": "bb149aac-5ff4-497c-bb73-acb751e20a11",
      "service_name": "service-hutest",
      "support_app_code": false
    }
  ],
  "count": 1,
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
