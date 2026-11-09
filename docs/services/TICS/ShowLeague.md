# ShowLeague

功能描述：用户可以使用该接口获取联盟详细信息。

- 云服务：TICS（TICS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/leagues/{{league_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --league_id
    required    string    path    联盟id，最大32位，字母和数字组成
```

## 请求示例

```bash
hcloud TICS ShowLeague --cli-profile=profileName --project_id=value --league_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  bcs_channel_name
    string    BCS通道名称
  bcs_ip
    string    BCS浏览器ip
  bcs_org_name
    string    BCS组织名称
  block_chain_id
    string    BCS服务实例ID
  block_chain_name
    string    BCS服务实例名称
  create_date
    string    创建日期
  create_time
    integer    创建时间
  creator_id
    string    创建人id
  creator_name
    string    创建人名称
  description
    string    描述信息
  dp_enabled
    boolean    是否开启差分隐私
  expire_time
    integer    过期时间
  id
    string    联盟id
  is_access_control
    boolean    是否开启访问控制
  is_need_approval
    boolean    是否开启审批
  league_status
    string    联盟状态,CREATING.创建中,CREATE_FAILED.创建失败,NORMAL.正常,UPDATING.升级中,UPDATE_FAILED.升级失败,ROLLING.回滚中,ROLL_FAILED.回滚失败,DELETING.删除中,DELETE_FAILED.删除失败,DELETED.已删除
  name
    string    联盟名称
  partners
    integer    联盟成员数
  privacy_protection_type
    string    隐私保护级别,STANDARD.标准,HIGH.高
  resource_spec_code
    string    资源规格
  type
    string    参与类型,OWNER.所有者,PARTNER.参与者
  version
    string    联盟版本
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "create_date": "2022-10-08T08:03:08.000+00:00",
  "create_time": 1665216188000,
  "creator_id": "098593b08f00d2a34f64c004408b64bc",
  "creator_name": "user2",
  "description": "jj",
  "dp_enabled": true,
  "expire_time": 0,
  "id": "ef73b252a0ad4b5db21a12c40a413b2f",
  "is_access_control": false,
  "is_need_approval": true,
  "league_status": "NORMAL",
  "name": "1.14.1升级验证",
  "partners": 3,
  "privacy_protection_type": "HIGH",
  "type": "OWNER",
  "version": "1.15.1"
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
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
