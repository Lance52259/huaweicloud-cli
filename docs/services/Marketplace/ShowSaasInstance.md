# ShowSaasInstance

查询Saas资源实例

- 云服务：Marketplace（Marketplace）
- 接口版本：v1
- 请求方式：`POST /api/mkp-openapi-public/global/v1/saas-instance/query`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --resource_id
    required    string    body    资源id
```

## 请求示例

```bash
hcloud Marketplace ShowSaasInstance --cli-profile=profileName --resource_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  error_code
    string    返回码
  error_msg
    string    返回描述
  data.resource_id
    string    资源id
  data.instance_id
    string    实例id
  data.app_info.front_end_url
    string    前台地址，客户购买商品后，可以访问的网站地址。
  data.app_info.admin_url
    string    管理地址，客户购买商品后，可以访问的管理后台地址。
  data.app_info.user_name
    string    管理员帐号
  data.app_info.password
    string    管理员初始密码
  data.app_info.memo
    string    备注
  data.app_info.extend_params
    string    拓展参数，key-value结构列表
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务暂无内置错误码数据。
