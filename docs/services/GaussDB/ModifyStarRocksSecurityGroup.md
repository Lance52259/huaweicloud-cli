# ModifyStarRocksSecurityGroup

修改StarRocks安全组。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/instances/{{instance_id}}/starrocks/security-group`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。默认en-us。 取值范围： - en-us - zh-cn
  --instance_id
    required    string    path    StarRocks实例ID，严格匹配UUID规则。
  --security_group_id
    required    string    body    安全组ID。如果实例所选用的子网开启网络ACL进行访问控制，则该参数非必选。如果未开启ACL进行访问控制，则该参数必选。获取方法如下：
    
    方法1：登录虚拟私有云服务的控制台界面，在安全组的详情页面查找安全组ID。
    
    方法2：通过虚拟私有云服务的API接口查询，具体操作可参考查询安全组列表。
```

## 请求示例

```bash
hcloud GaussDB ModifyStarRocksSecurityGroup --cli-profile=profileName --project_id=value --instance_id=value --security_group_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "job_id": "467258e0-4e6e-4167-b072-7f4e23231bf3"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DBS.200022",
  "error_msg": "实例不存在"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "DBS.200022",
  "error_msg": "实例不存在"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
