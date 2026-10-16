# SearchVisionActiveCode

企业管理员分页查询激活码，支持激活码、终端名称模糊查询。

- 云服务：Meeting（Meeting）
- 接口版本：v1
- 请求方式：`GET /v1/usg/dcs/corp/vision/activecode`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Access-Token
    required    string    header    Access Token。通过[[执行App ID鉴权](https://support.huaweicloud.com/api-meeting/meeting_21_0311.html)](tag:hws) [[执行App ID鉴权](https://support.huaweicloud.com/intl/zh-cn/api-meeting/meeting_21_0311.html)](tag:hk)接口返回的accessToken。
  --devType
    optional    string    query    终端类型。
    - idea-hub:智能协作大屏
    - huawei-vision:智慧屏TV
    - welink-desktop(iwb):SmartRooms会议版
    - smart-rooms：SmartRooms完整版
  --limit
    optional    integer    query    查询数量。
    默认值：10。
  --offset
    optional    integer    query    查询偏移量,若超过最大数量，则返回最后一页的数据。
    默认值：0。
  --searchKey
    optional    string    query    搜索条件,支持激活码、终端名称模糊搜索。
```

## 请求示例

1. 执行 `hcloud Meeting SearchVisionActiveCode --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Meeting SearchVisionActiveCode --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "devType": "value",
    "limit": 1,
    "offset": 1,
    "searchKey": "value"
  }
}
```

```bash
hcloud Meeting SearchVisionActiveCode --cli-profile=profileName --cli-jsonInput=request.json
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
  data.[N].id
    string    激活码唯一标识。
  data.[N].activeCode
    string    激活码。
  data.[N].devName
    string    终端名称。
  data.[N].devType
    string    终端类型。
  data.[N].deptCode
    string    部门编码。
  data.[N].deptName
    string    部门名称。
  data.[N].expireDate
    integer    失效时间戳。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "data": [
    {
      "activeCode": "324****97",
      "deptCode": "1",
      "deptName": "测试部门",
      "devName": "test_device",
      "devType": "idea-hub",
      "expireDate": 1611250137942,
      "id": "6d35397d67504dd1b7e1766a25f1be12"
    }
  ],
  "limit": 10,
  "offset": 0
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
