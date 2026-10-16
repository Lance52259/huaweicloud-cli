# ResetAppKey

企业默认管理员重置企业应用appkey

- 云服务：Meeting（Meeting）
- 接口版本：v1
- 请求方式：`PUT /v2/usg/acs/corp/app/{{app_id}}/reset`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Access-Token
    required    string    header    Access Token。通过[[执行App ID鉴权](https://support.huaweicloud.com/api-meeting/meeting_21_0311.html)](tag:hws) [[执行App ID鉴权](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0311.html)](tag:hk)接口返回的accessToken。
  --app_id
    required    string    path    企业应用ID
```

## 请求示例

```bash
hcloud Meeting ResetAppKey --cli-profile=profileName --X-Access-Token=value --app_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  app_name
    string    企业应用名称
  app_id
    string    企业应用ID
  app_key
    string    企业应用appkey
  description
    string    企业应用描述
  create_time
    string    企业应用创建时间
  last_update_time
    string    最近修改时间
  status
    integer    企业应用状态 
    * 0：正常 
    * 1：停用
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "app_id": "130436e5b34d4859a87f667a2d626a83",
  "app_key": "4654sdfgs2343214sdfhgsftjty8rt66jf5h4rg43fasdrf5g4se8d9r4tbq4s5d",
  "app_name": "企业应用测试",
  "create_time": "2024-06-28 23:13:07",
  "description": "测试使用",
  "last_update_time": "2024-06-28 23:13:07",
  "status": 0
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
