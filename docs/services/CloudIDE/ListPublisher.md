# ListPublisher

获取当前用户下的发布商列表

- 云服务：CloudIDE（CloudIDE）
- 接口版本：v2
- 请求方式：`GET /v1/marketplace/publishers/mine`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --name
    optional    string    query    发布商名称
```

## 请求示例

```bash
hcloud CloudIDE ListPublisher --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result.[N].code_repo
    string    代码地址
  result.[N].created_time
    string    创建时间
  result.[N].description
    string    发布商描述
  result.[N].eamap_info
    string    EAMAP注册信息
  result.[N].email
    string    邮箱
  result.[N].espase_group
    string    espase交流群号
  result.[N].extension_count
    integer    插件数量
  result.[N].id
    string    发布商ID
  result.[N].identifier
    string    唯一标志
  result.[N].is_open
    boolean    开源发布商,0:非开源; 1:开源;
  result.[N].is_org
    boolean    发布商或组织,0:发布商; 1:组织;
  result.[N].logo_url
    string    发布商logo
  result.[N].member_count
    integer    成员数量
  result.[N].name
    string    发布商名称
  result.[N].official
    boolean    是否是官方发布商
  result.[N].owners.[N].domain_id
    string    租户ID
  result.[N].owners.[N].extension_count
    integer    插件数量
  result.[N].owners.[N].role
    string    角色名称
  result.[N].owners.[N].role_id
    integer    角色ID
  result.[N].owners.[N].role_value
    string    发布商或插件ID
  result.[N].owners.[N].user_id
    string    用户ID
  result.[N].owners.[N].user_name
    string    用户名
  result.[N].publisher_review
    boolean    是否开启发布商审核,1:开启；0:关闭
  result.[N].role
    string    角色
  result.[N].status
    boolean    状态,0:禁用; 1:正常;
  result.[N].suite_count
    integer    匹配数量
  result.[N].support_url
    string    支持地址
  result.[N].system_review
    boolean    是否忽略系统审核,1:忽略；0:不忽略
  result.[N].updated_time
    string    更新时间
  result.[N].web_url
    string    官网地址
  status
    string    状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": [
    {
      "created_time": "2022-04-01 09:54:26",
      "description": "Spring Boot Extension Pack",
      "email": "xuhui80@huawei.com",
      "id": "cc809483-21b8-473b-bd65-ff87efb261fa",
      "identifier": "huawei",
      "is_open": false,
      "name": "Spring Boot Extension Pack",
      "official": false,
      "publisher_review": false,
      "role": "Owner",
      "status": true,
      "system_review": false,
      "updated_time": "2023-02-15 15:29:12"
    },
    {
      "created_time": "2022-04-01 09:54:26",
      "description": "fast-run-appc",
      "email": "test@qq.com",
      "id": "6251b1ee539f4c02ad4b83daeda81633",
      "identifier": "devcloud_cloudide_pwx501764_g0",
      "is_open": false,
      "name": "fast-run-app",
      "official": false,
      "publisher_review": false,
      "role": "Owner",
      "status": true,
      "system_review": false,
      "updated_time": "2022-09-08 11:01:10",
      "web_url": ""
    }
  ],
  "status": "success"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
