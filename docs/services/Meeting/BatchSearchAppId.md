# BatchSearchAppId

企业默认管理员分页查询企业应用

- 云服务：Meeting（Meeting）
- 接口版本：v1
- 请求方式：`GET /v2/usg/acs/corp/apps`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Access-Token
    required    string    header    Access Token。通过[[执行App ID鉴权](https://support.huaweicloud.com/api-meeting/meeting_21_0311.html)](tag:hws) [[执行App ID鉴权](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0311.html)](tag:hk)接口返回的accessToken。
  --limit
    optional    integer    query    查询数量。
    默认值：10。
  --offset
    optional    integer    query    查询偏移量,若超过最大数量，则返回最后一页的数据。
    默认值：0。
```

## 请求示例

```bash
hcloud Meeting BatchSearchAppId --cli-profile=profileName --X-Access-Token=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  offset
    integer    页面起始页，从0开始。
  limit
    integer    每页显示的条目数量。
    默认值：10。
  count
    integer    总数量。
  data.[N].app_name
    string    企业应用名称
  data.[N].app_id
    string    企业应用ID
  data.[N].app_key
    string    企业应用appkey
  data.[N].description
    string    企业应用描述
  data.[N].create_time
    string    企业应用创建时间
  data.[N].last_update_time
    string    最近修改时间
  data.[N].status
    integer    企业应用状态 
    * 0：正常 
    * 1：停用
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "data": [
    {
      "app_id": "130436e5b34d4859a87f667a2d626a83",
      "app_name": "企业应用添加测试",
      "create_time": "2024-06-28 19:13:07",
      "description": "测试使用",
      "last_update_time": "2024-06-28 19:13:07",
      "status": 0
    }
  ],
  "limit": 10,
  "offset": 0
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
