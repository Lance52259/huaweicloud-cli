# ListManagerWorkSpaces

获取工作空间列表

- 云服务：DataArtsStudio（DataArtsStudio）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/workspaces/{{instance_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    DataArtsStudio实例id
  --limit
    optional    integer    query    分页记录数，默认20
  --offset
    optional    integer    query    数据偏移量。默认0
```

## 请求示例

```bash
hcloud DataArtsStudio ListManagerWorkSpaces --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    当前工作空间用户记录数
  total_page
    integer    查询结果总页数
  data.[N].bad_record_location_name
    string    DLI脏数据OBS路径
  data.[N].description
    string    工作空间描述
  data.[N].eps_id
    string    企业项目id，如果当前为公有云，且用户开启企业项目，则必选
  data.[N].job_log_location_name
    string    作业日志OBS路径
  data.[N].name
    string    工作空间名称
  data.[N].id
    string    工作空间id
  data.[N].is_default
    integer    是否为默认空间，0为私有空间，1为默认空间，2为公共空间
  data.[N].owner_name
    string    创建者名称
  data.[N].project_id
    string    项目id
  data.[N].domain_id
    string    当前租户所属domain id
  data.[N].instance_id
    string    当前工作空间所属实例id
  data.[N].create_time
    number    创建时间
  data.[N].create_user
    string    创建用户名称
  data.[N].member_num
    integer    当前工作空间成员数量
  data.[N].update_time
    number    更新时间
  data.[N].update_user
    string    更新用户名称
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "data": [
    {
      "bad_record_location_name": "obs://aaaaa111/",
      "create_time": 1598863533951,
      "create_user": "ei_dlf_l00341563",
      "description": "",
      "domain_id": "61c2cde19d9c47cfb2123d4c8ec0d1e8",
      "eps_id": "86d8ea6e-2dc8-4f6d-b44d-9c0bb655232b",
      "id": "dee0f3ba02d34ac9b5a5a80eb81a4536",
      "instance_id": "117962bba58643d9b1a873e3cb3b2311",
      "is_default": 0,
      "job_log_location_name": "obs://aos1e8/ccc/",
      "member_num": 1,
      "name": "tesfasdfasdf",
      "owner_name": "ei_dlf_l00341563",
      "project_id": "62099355b894428e8916573ae635f1f9",
      "update_time": 1598863533951,
      "update_user": "ei_dlf_l00341563"
    }
  ],
  "total_page": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
