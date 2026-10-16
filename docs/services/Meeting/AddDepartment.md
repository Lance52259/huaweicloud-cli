# AddDepartment

企业管理员通过该接口添加部门，最多支持10级部门，每级子部门最多支持100个，默认企业最大部门数量为10000个。

- 云服务：Meeting（Meeting）
- 接口版本：v1
- 请求方式：`POST /v1/usg/dcs/corp/dept`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Access-Token
    required    string    header    Access Token。通过[[执行App ID鉴权](https://support.huaweicloud.com/api-meeting/meeting_21_0311.html)](tag:hws) [[执行App ID鉴权](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0311.html)](tag:hk)接口返回的accessToken。
  --deptName
    required    string    body    部门名称。
  --deptCode
    optional    string    body    部门编码，企业内唯一，若携带则以携带为准，不支持修改。
  --designatedOutDeptCodes.[N]
    optional    array<string>    body    允许访问的部门列表,仅outPermission为DESIGNATED_DEPARTMENT时有效，最多支持配置150个部门。
  --inPermission
    optional    string    body    其他用户对该部门下用户的访问权限。
    * UNLIMITED：默认，不做限制
    * OPEN：公开，其他部门都可访问（无论对方权限如何配置）
  --note
    optional    string    body    备注。
  --outPermission
    optional    string    body    该部门下用户访问权限控制。
    - UNLIMITED：不限制
    - ONLY_SELF：仅能查询自己
    - SELF_AND_CHILD_DEPARTMENT：该部门下用户能查询本部门及子部门通讯
    - DESIGNATED_DEPARTMENT：该部门下用户能查询指定部门通讯录
  --parentDeptCode
    optional    string    body    父部门编码，默认为根部门。
    默认值：1。
  --sortLevel
    optional    integer    body    部门排序号，序号越小,部门排序越靠前。
```

## 请求示例

1. 执行 `hcloud Meeting AddDepartment --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Meeting AddDepartment --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "deptCode": "value",
    "deptName": "value",
    "designatedOutDeptCodes": [
      {}
    ],
    "inPermission": "value",
    "note": "value",
    "outPermission": "value",
    "parentDeptCode": "value",
    "sortLevel": 1
  }
}
```

```bash
hcloud Meeting AddDepartment --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  value
    string    返回结果。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "value": "deptcode123456"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "USG.201030000",
  "error_msg": "部门不存在",
  "request_id": "208b6e4c92074487bc43292f8554561e"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "USG.000000004",
  "error_msg": "Illegal request",
  "request_id": "208b6e4c92074487bc43292f8554561e"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
