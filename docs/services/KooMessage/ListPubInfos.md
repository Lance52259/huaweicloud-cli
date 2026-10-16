# ListPubInfos


支持根据用户提供的过滤条件查询服务号列表。

- 云服务：KooMessage（KooMessage）
- 接口版本：v1
- 请求方式：`GET /v1/aim-sa/pubs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --approve_state
    optional    integer    query    审核状态。
    
    - 1：审核中
    - 2：审核通过
    - 3：驳回
  --end_time
    optional    string    query    结束上线时间，格式为：yyyy-MM-ddTHH:mm:ssZ。
  --industry
    optional    string    query    服务号所属行业。
    - 1：金融理财
    - 2：社交通讯
    - 3：影音娱乐
    - 4：旅游出行
    - 5：购物
    - 6：本地生活
    - 7：运动健康
    - 8：教育培训
    - 9：新闻阅读
    - 10：运营商 
    - 11：其他
  --limit
    optional    integer    query    每页显示的条目数量。
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询，offset大于等于0。
  --pub_name
    optional    string    query    服务号名称。
  --start_time
    optional    string    query    开始上线时间，格式为：yyyy-MM-ddTHH:mm:ssZ。
  --state
    optional    integer    query    服务号状态。 
    - 1：未生效 
    - 2：已生效 
    - 3：已失效 
    - 4：已冻结
```

## 请求示例

1. 执行 `hcloud KooMessage ListPubInfos --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud KooMessage ListPubInfos --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "approve_state": 1,
    "end_time": "value",
    "industry": "value",
    "limit": 1,
    "offset": 1,
    "pub_name": "value",
    "start_time": "value",
    "state": 1
  }
}
```

```bash
hcloud KooMessage ListPubInfos --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.page_info.offset
    integer    偏移量，表示从此偏移量开始查询，offset大于等于0。
  data.page_info.limit
    integer    每页显示的条目数量。
  data.page_info.total
    integer    总条数。
  data.data.[N].pub_id
    string    服务号ID。
  data.data.[N].oper_time
    string    最新操作时间，格式：yyyy-MM-ddTHH:mm:ssZ。
  data.data.[N].state
    integer    服务号状态。 
    - 1：未生效
    - 2：已生效
    - 3：已失效
    - 4：已冻结
  data.data.[N].online_time
    string    上线时间，格式为：yyyy-MM-ddTHH:mm:ssZ。
  data.data.[N].company_name
    string    企业名称。
  data.data.[N].pub_name
    string    服务号名称。
  data.data.[N].logo_img
    string    服务号LOGO图片资源ID。
  data.data.[N].logo_url
    string    服务号LOGO图片URL。
  data.data.[N].authorization_files.{*}
    string    授权证明图片的OBSURL地址。
  data.data.[N].auto_get_port
    integer    是否授权系统自动收集端口。 
    
    - 0：否 
    - 1：是
  data.data.[N].industry
    integer    从事行业，默认取服务号所属商家的行业分类。 
    - 1：金融理财 
    - 2：社交通讯 
    - 3：影音娱乐 
    - 4：旅游出行 
    - 5：购物 
    - 6：本地生活 
    - 7：运动健康 
    - 8：教育培训 
    - 9：新闻阅读 
    - 10：运营商 
    - 11：其他
  data.data.[N].pub_abstract
    string    服务号简介。
  data.data.[N].signs_for_auto_get_port.[N]
    array<string>    自动收集端口使用的签名列表。
    
    > auto_get_port为1时，该字段为必填，每个签名长度为2-18个字符，每个服务号签名不可以重复。
  data.data.[N].company_id
    string    企业ID。
  data.data.[N].pub_remark
    string    服务号备注。
  data.data.[N].approve_state
    integer    审核状态。
    - 1：审核中
    - 2：审核通过
    - 3：驳回
  data.data.[N].areas_for_auto_get_port.[N]
    array<string>    自动收集端口生效的地区列表。地区取值见《地区名称列表》。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": [
    {
      "authorization_files": {
        "63e2a3d465744bf69cf0321bd3e9bfb2": "AimSauploadService/75356fb37c5b4067ba691ea2026ec69e3.png"
      },
      "auto_get_port": 1,
      "company_id": "6b3dd34b00e94326908720fa97f2b132",
      "industry": 1,
      "logo_img": "ab44b435b7a442a59e199735a9e3ce26",
      "logo_url": "AimSauploadService/1dc408cff6b147a690f19732a42731273.png",
      "online_time": "2022-06-07T14:08:09Z",
      "oper_time": "2022-06-01T15:03:36Z",
      "pub_abstract": "我来一首天籁吧",
      "pub_id": "9405df1846a348e0b997d855bf80acc7",
      "pub_name": "轰趴馆-K歌",
      "pub_remark": "K歌",
      "state": 1
    }
  ],
  "page_info": {
    "limit": 1,
    "offset": 0,
    "total": 143
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
