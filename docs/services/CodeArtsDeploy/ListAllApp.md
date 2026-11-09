# ListAllApp

查询项目下应用列表。

- 云服务：CodeArtsDeploy（CodeArtsDeploy）
- 接口版本：v2
- 请求方式：`POST /v1/applications/list`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --page
    required    integer    body    分页页码， 表示从此页开始查询， page大于等于1
  --project_id
    required    string    body    项目id
  --size
    required    integer    body    每页显示的条目数量，size小于等于100
  --group_id
    optional    string    body    应用的分组id，传入no_grouped为查询未分组的应用
  --search
    optional    string    body    检索关键字，应用名称模糊匹配
  --sort_by
    optional    string    body    排序顺序，正序（ASC）或者逆序（DESC)
  --sort_name
    optional    string    body    排序字段的名称，当前仅支持name和startTime
  --states.[N]
    optional    array<string>    body    应用最后一次执行的状态
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsDeploy ListAllApp --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsDeploy ListAllApp --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "group_id": "string",
    "page": 0,
    "project_id": "string",
    "search": "string",
    "size": 0,
    "sort_by": "string",
    "sort_name": "name",
    "states": [
      {}
    ]
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsDeploy ListAllApp --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_num
    integer    总数
  result.[N].id
    string    应用id
  result.[N].name
    string    应用名称
  result.[N].duration
    string    部署时间
  result.[N].is_disable
    boolean    当前应用是否被禁用
  result.[N].project_id
    string    项目id
  result.[N].project_name
    string    项目名称
  result.[N].is_care
    boolean    当前用户是否已收藏
  result.[N].can_modify
    boolean    是否有编辑权限
  result.[N].can_delete
    boolean    是否有删除的权限
  result.[N].can_view
    boolean    是否有查看权限
  result.[N].can_execute
    boolean    是否有部署权限
  result.[N].can_copy
    boolean    是否有复制权限
  result.[N].can_manage
    boolean    是否有编辑应用权限矩阵的权限
  result.[N].can_create_env
    boolean    是否有创建环境的权限
  result.[N].can_disable
    boolean    是否有禁用应用的权限
  result.[N].deploy_system
    string    部署类型模式，包括deployTemplate、ansible、shell
  result.[N].create_user_id
    string    应用创建者用户id
  result.[N].create_tenant_id
    string    应用创建者租户id
  result.[N].create_time
    string    创建时间
  result.[N].update_time
    string    修改时间
  result.[N].execution_time
    string    最后一次部署时间
  result.[N].end_time
    string    部署结束时间
  result.[N].execution_state
    string    部署状态
  result.[N].release_id
    integer    部署记录序列号
  result.[N].executor_id
    string    部署者id
  result.[N].executor_nick_name
    string    部署者名称
  result.[N].arrange_infos.[N].id
    string    部署任务id
  result.[N].arrange_infos.[N].state
    string    部署任务状态
  result.[N].arrange_infos.[N].deploy_system
    string    部署任务类型
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": [
    {
      "arrange_infos": [
        {
          "deploy_system": "deployTemplate",
          "id": "e700f15965694253940502911220d76b",
          "state": "failed"
        }
      ],
      "can_copy": true,
      "can_create_env": false,
      "can_delete": true,
      "can_disable": false,
      "can_execute": true,
      "can_manage": false,
      "can_modify": true,
      "can_view": true,
      "create_tenant_id": "208fbb09068e4820b9209ef9ff4da73d",
      "create_time": "2023-07-05 20:34:40.0",
      "create_user_id": "04ec4661a8df4359b50980a9c958c86d",
      "duration": "00:00:17",
      "end_time": "2023-08-18 09:40:33",
      "execution_state": "failed",
      "execution_time": "2023-08-18 09:40:16",
      "executor_id": "6baa7454109d47c192f22078fe6cda20",
      "executor_nick_name": "测试账号",
      "id": "cb439d016d8641c8a44c177a121fad15",
      "is_care": false,
      "is_disable": true,
      "name": "Test",
      "project_id": "1ff8aa6dda4643bd9cbdbb588fb24bde",
      "project_name": "项目1",
      "release_id": 4,
      "update_time": "2023-08-02 14:20:30.0"
    }
  ],
  "total_num": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
