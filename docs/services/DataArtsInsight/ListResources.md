# ListResources

仪表板和大屏资源统一

- 云服务：DataArtsInsight（DataArtsInsight）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/resources/{{resource_type}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Workspace-Id
    required    string    header    工作空间ID，即控制台的项目ID。
  --resource_type
    required    string    path    资源类型
```

## 请求示例

```bash
hcloud DataArtsInsight ListResources --cli-profile=profileName --project_id=value --X-Workspace-Id=value --resource_type=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    总数
  page_data.[N].id
    string    -
  page_data.[N].name
    string    资源名称
  page_data.[N].create_user_name
    string    创建者
  page_data.[N].create_date
    integer    创建日期
  page_data.[N].update_user_name
    string    更新者
  page_data.[N].update_date
    integer    更新日期
  page_data.[N].status
    integer    发布状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 82,
  "page_data": [
    {
      "create_date": 1686726199153,
      "create_user_name": "ei_dlv_l00456193_01",
      "id": "23c03545-727e-40fe-a788-e1042ae9086d",
      "name": "未命名仪表板",
      "status": 1,
      "update_date": 1686726199166,
      "update_user_name": "ei_dlv_l00456193_01"
    },
    {
      "create_date": 1683536491661,
      "create_user_name": "ei_dlv_l00456193_01",
      "id": "15ea17db-0460-4cc4-a7ff-2603d6e0ed51",
      "name": "未命名报表",
      "status": 1,
      "update_date": 1687939334270,
      "update_user_name": "ei_dlv_l00456193_01"
    },
    {
      "create_date": 1688626330192,
      "create_user_name": "ei_dlv_l00456193_01",
      "id": "de299077-df33-40d7-80c5-d990bb33d01e",
      "name": "未命名仪表板2",
      "status": 0,
      "update_date": 1688626330192,
      "update_user_name": "ei_dlv_l00456193_01"
    },
    {
      "create_date": 1688626436880,
      "create_user_name": "ei_dlv_l00456193_01",
      "id": "2588fc29-dd7e-4c0d-bcf2-9738d3b786c8",
      "name": "qfutest",
      "status": 1,
      "update_date": 1688626436899,
      "update_user_name": "ei_dlv_l00456193_01"
    },
    {
      "create_date": 1688630509221,
      "create_user_name": "ei_dlv_l00456193_01",
      "id": "e2e49bf0-d0b1-4711-ad08-62735dc5a318",
      "name": "未命名仪表板fsdcxcx",
      "status": 1,
      "update_date": 1689319045358,
      "update_user_name": "ei_dlv_l00456193_01"
    },
    {
      "create_date": 1686137472252,
      "create_user_name": "ei_dlv_l00456193_01",
      "id": "bfa9d854-8c6f-41cb-9fc9-7a5b2fb53027",
      "name": "test-pie-hzq",
      "status": 1,
      "update_date": 1689642992283,
      "update_user_name": "ei_dlv_l00456193_01"
    },
    {
      "create_date": 1689157091215,
      "create_user_name": "ei_dlv_l00456193_01",
      "id": "2bca0423-07d5-41b1-85cb-da7d6f32d231",
      "name": "20230712test",
      "status": 1,
      "update_date": 1690164875271,
      "update_user_name": "ei_dlv_l00456193_01"
    },
    {
      "create_date": 1690967855817,
      "create_user_name": "ei_dlv_l00456193_01",
      "id": "37d6a654-2a1a-4e80-84fd-7fc4ae6752a7",
      "name": "开启行级权限查询报错问题",
      "status": 1,
      "update_date": 1690967855850,
      "update_user_name": "ei_dlv_l00456193_01"
    },
    {
      "create_date": 1691132402887,
      "create_user_name": "ei_dlv_l00456193_01",
      "id": "079aa087-61d1-4fc4-823c-6d5d57db1ecf",
      "name": "wuh_test_nl2sql_error",
      "status": 1,
      "update_date": 1691132402906,
      "update_user_name": "ei_dlv_l00456193_01"
    },
    {
      "create_date": 1691466448811,
      "create_user_name": "ei_dlv_l00456193_01",
      "id": "968dcea2-1dac-40ec-a711-f0728dc9d0e5",
      "name": "koosight-hzq",
      "status": 0,
      "update_date": 1691466448811,
      "update_user_name": "ei_dlv_l00456193_01"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
