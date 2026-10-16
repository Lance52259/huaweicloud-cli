# UpdateAPIGroup

修改API分组属性。其中name和remark可修改，其他属性不可修改。

- 云服务：APIG（APIG）
- 接口版本：v1
- 请求方式：`PUT /v1.0/apigw/api-groups/{{group_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --group_id
    required    string    path    分组的编号
  --name
    required    string    body    API分组的名称。
    长度为3 ~ 64位的字符串，字符串由中文、英文字母、数字、“_”组成，且只能以英文或中文开头。
    > 中文字符必须为UTF-8或者unicode编码。
  --remark
    optional    string    body    API分组描述。
    长度最大不超过255个字符。
    > 中文字符必须为UTF-8或者unicode编码。
```

## 请求示例

```bash
hcloud APIG UpdateAPIGroup/v1 --cli-profile=profileName --group_id=value --name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  url_domains.[N].id
    string    域名编号
  url_domains.[N].domain
    string    访问域名
  url_domains.[N].cname_status
    integer    域名cname状态：
    - 1：未解析
    - 2：解析中
    - 3：解析成功
    - 4：解析失败
  url_domains.[N].ssl_id
    string    SSL证书编号
  url_domains.[N].ssl_name
    string    SSL证书名称
  call_limits
    integer    流控时长内分组下的API的总访问次数限制，默认不限，请根据服务的负载能力自行设置
  update_time
    string    最近修改时间
  name
    string    名称
  time_unit
    string    流控的时间单位
  on_sell_status
    integer    是否已上架云商店：
    - 1：已上架
    - 2：未上架
    - 3：审核中
  remark
    string    描述
  sl_domain
    string    系统默认分配的子域名
  sl_domains.[N]
    array<string>    系统默认分配的子域名列表
  id
    string    编号
  time_interval
    integer    流控时长
  register_time
    string    创建时间
  status
    integer    状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "id": "02a8ab3c-b278-4de5-a096-852829671ae7",
  "name": "api_group_001",
  "on_sell_status": 2,
  "register_time": "2017-12-28T11:57:35Z",
  "remark": "分组001",
  "sl_domain": "19e62eca-43d9-4ce2-a478-b3f48e67fb91.apigw.example.com",
  "sl_domains": [
    "0e91b83b-0774-4e8e-b187-2d695ed4743b.apigw.example.com",
    "0e91b83b-0774-4e8e-b187-2d695ed4743b.apigw.example.cn"
  ],
  "status": 1,
  "update_time": "2017-12-28T11:57:35Z"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
