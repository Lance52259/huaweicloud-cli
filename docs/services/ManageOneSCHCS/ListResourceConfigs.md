# ListResourceConfigs

查询应用资源关系列表。

- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`GET /rest/application/v3.0/applications/resource-config`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --limit
    optional    string    query    分页查询，每页查询数据条数的最大值，1~100 ，默认值：10。
  --resource_type
    optional    string    query    在应用新增的资源类型（可通过/rest/application/v3.0/resource-configs查询）。
  --start
    optional    string    query    起始分页，默认值为0。
```

## 请求示例

```bash
hcloud ManageOneSCHCS ListResourceConfigs --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "resources_configs": [
    {
      "cmdb_url": "",
      "extend_params": "",
      "order": 1,
      "params": "{\"CLOUD_ORACLE\":{\"redirect_url\":\"xxxxx\",\"type_en\":\"oracle\",\"type_ch\":\"oracle数据库\",\"type_order\":1,\"property\":[{\"key\":\"id\",\"key_en\":\"id\",\"key_ch\":\"id\",\"isShow\":true,\"width\":\"20%\"},{\"key\":\"name\",\"key_en\":\"name\",\"key_ch\":\"名称\",\"isShow\":true,\"width\":\"20%\"},{\"key\":\"manageIp\",\"key_en\":\"Manage IP\",\"key_ch\":\"管理IP\",\"isShow\":true,\"width\":\"20%\"},{\"key\":\"vdcId\",\"key_en\":\"VDC\",\"key_ch\":\"归属VDC\",\"isShow\":true,\"width\":\"20%\"}]}}",
      "resource_type": "CLOUD_ORACLE",
      "show": true
    }
  ],
  "total": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "msg": "错误原因"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
