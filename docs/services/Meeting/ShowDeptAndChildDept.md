# ShowDeptAndChildDept

企业管理员通过该接口查询部门及其一级子部门列表。

- 云服务：Meeting（Meeting）
- 接口版本：v1
- 请求方式：`GET /v1/usg/dcs/member/dept/{{dept_code}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Access-Token
    required    string    header    Access Token。通过[[执行App ID鉴权](https://support.huaweicloud.com/api-meeting/meeting_21_0311.html)](tag:hws) [[执行App ID鉴权](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0311.html)](tag:hk)接口返回的accessToken。
  --dept_code
    required    string    path    部门编码。
    > 根部门的部门编码是1。
```

## 请求示例

```bash
hcloud Meeting ShowDeptAndChildDept --cli-profile=profileName --X-Access-Token=value --dept_code=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  corpId
    string    企业ID。
  deptCode
    string    部门编码。
  deptLevel
    integer    部门层级。
  deptName
    string    部门名称。
  deptNamePath
    string    部门名路径。
  isLeafNode
    boolean    是否叶子节点。
  parentDeptCode
    string    父部门编码。
  deptCodePath
    string    部门编码路径。
  note
    string    备注。
  inPermission
    string    其他用户对该部门下用户的访问权限。
  outPermission
    string    该部门下用户访问权限控制。
  designatedOutDeptCodes.[N].id
    string    唯一标识。
  designatedOutDeptCodes.[N].mark
    string    id对应的回显描述，一般为名称等。
  childDepts.[N].deptCode
    string    部门编码，企业内唯一。
  childDepts.[N].deptLevel
    integer    部门层级。
  childDepts.[N].deptName
    string    部门名称。
  childDepts.[N].deptNamePath
    string    部门名路径。
  childDepts.[N].isLeafNode
    boolean    是否叶子节点。
  childDepts.[N].parentDeptCode
    string    父部门编码。
  childDepts.[N].deptCodePath
    string    部门编码路径。
  childDepts.[N].note
    string    备注。
  childDepts.[N].corpId
    string    企业ID。
  childDepts.[N].inPermission
    string    其他用户对该部门下用户的访问权限。
  childDepts.[N].outPermission
    string    该部门下用户访问权限控制。
  childDepts.[N].designatedOutDeptCodes.[N].id
    string    唯一标识。
  childDepts.[N].designatedOutDeptCodes.[N].mark
    string    id对应的回显描述，一般为名称等。
  childDepts.[N].sortLevel
    integer    部门排序号。
  sortLevel
    integer    部门排序号。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "childDepts": [
    {
      "corpId": "34733",
      "deptCode": "deptcode123456",
      "deptCodePath": "1#deptcode123456",
      "deptLevel": 2,
      "deptName": "综合管理部",
      "deptNamePath": "根部门#deptNamePath",
      "designatedOutDeptCodes": [
        {
          "id": "1",
          "mark": "根部门"
        }
      ],
      "inPermission": "UNLIMITED",
      "isLeafNode": true,
      "note": "负责公司XX, XX等业务",
      "outPermission": "DESIGNATED_DEPARTMENT",
      "parentDeptCode": "1",
      "sortLevel": 10000
    }
  ],
  "corpId": "34733",
  "deptCode": "1",
  "deptCodePath": "1",
  "deptLevel": 1,
  "deptName": "根部门",
  "deptNamePath": "deptNamePath",
  "designatedOutDeptCodes": [],
  "inPermission": "UNLIMITED",
  "isLeafNode": false,
  "note": null,
  "outPermission": "UNLIMITED",
  "parentDeptCode": null,
  "sortLevel": 1000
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
