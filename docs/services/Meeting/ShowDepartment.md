# ShowDepartment

通过部门编码查询部门信息。

- 云服务：Meeting（Meeting）
- 接口版本：v1
- 请求方式：`GET /v1/usg/abs/departments/{{dept_code}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Access-Token
    required    string    header    Access Token。通过[[执行App ID鉴权](https://support.huaweicloud.com/api-meeting/meeting_21_0311.html)](tag:hws) [[执行App ID鉴权](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0311.html)](tag:hk)接口返回的accessToken。
  --dept_code
    required    string    path    部门编码。
```

## 请求示例

```bash
hcloud Meeting ShowDepartment --cli-profile=profileName --X-Access-Token=value --dept_code=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  deptCode
    string    部门编码。
  deptName
    string    部门名称。
  isLeafNodes
    boolean    是否为叶子节点（没有子部门的称为叶子节点）。
  childDepts.[N].deptCode
    string    部门编码。
  childDepts.[N].deptName
    string    部门名称。
  childDepts.[N].isLeafNodes
    boolean    是否为叶子节点（没有子部门的称为叶子节点）。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "childDepts": [
    {
      "deptCode": "rSD4S",
      "deptName": "子部门1",
      "isLeafNodes": true
    },
    {
      "deptCode": "OFFNk",
      "deptName": "子部门2",
      "isLeafNodes": false
    },
    {
      "deptCode": "ccYgH",
      "deptName": "子部门3",
      "isLeafNodes": true
    }
  ],
  "deptCode": "1",
  "deptName": "根部门",
  "isLeafNodes": false
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
