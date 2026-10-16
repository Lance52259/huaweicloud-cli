# ListEnterpriseProjects

查询企业项目。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/enterprise-projects`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。默认en-us。
    取值范围：
    - en-us
    - zh-cn
  --limit
    optional    integer    query    查询记录数。默认为100，不能为负数，最小值为1，最大值为100。
  --offset
    optional    integer    query    索引位置，偏移量。从第一条数据偏移offset条数据后开始查询，默认为0（偏移0条数据，表示从第一条数据开始查询），必须为数字，不能为负数。
```

## 请求示例

```bash
hcloud GaussDB ListEnterpriseProjects --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  enterprise_projects.[N].id
    string    企业项目ID。
  enterprise_projects.[N].name
    string    企业项目名称。
  enterprise_projects.[N].description
    string    描述。
  enterprise_projects.[N].status
    string    状态。 - 1：正常。 - 0：异常。
  enterprise_projects.[N].created
    string    创建时间，格式为“yyyy-mm-ddThh:mm:ssZ”。其中，T指某个时间的开始；Z指时区偏移量，例如偏移1个小时显示为+0100。
  enterprise_projects.[N].updated
    string    更新时间，格式为“yyyy-mm-ddThh:mm:ssZ”。其中，T指某个时间的开始；Z指时区偏移量，例如偏移1个小时显示为+0100。
  total_count
    integer    总数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "enterprise_projects": [
    {
      "created": null,
      "description": null,
      "id": 0,
      "name": "default",
      "status": 1,
      "updated": null
    },
    {
      "created": "2023-06-12T02:14:28+0000",
      "description": null,
      "id": "5c7d11e0-3201-4558-bcce-1172137cf7e2",
      "name": "sjw-eps",
      "status": 1,
      "updated": "2023-06-12T02:14:28+0000"
    },
    {
      "created": "2023-05-06T08:33:03+0000",
      "description": null,
      "id": "12093327-28dc-46c5-8ba6-d42c9236f9d6",
      "name": "adf",
      "status": 1,
      "updated": "2023-05-06T08:33:03+0000"
    },
    {
      "created": "2023-03-16T01:38:13+0000",
      "description": null,
      "id": "07d90b3f-422b-40c9-b9b3-6d00d1d7a60b",
      "name": "eps-test",
      "status": 1,
      "updated": "2023-03-16T01:38:13+0000"
    }
  ],
  "total_count": 4
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
