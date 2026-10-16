# ListPortalInfos


根据用户提供的过滤条件查找用户管理的主页列表。

- 云服务：KooMessage（KooMessage）
- 接口版本：v1
- 请求方式：`GET /v1/aim-sa/portals`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --begin_time
    optional    string    query    起始上线时间。格式为：yyyy-MM-ddTHH:mm:ssZ。
  --end_time
    optional    string    query    截止上线时间。格式为：yyyy-MM-ddTHH:mm:ssZ。
  --limit
    optional    integer    query    每页显示的条目数量。
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询，offset大于等于0。
  --pub_name
    optional    string    query    服务号名称。
  --state
    optional    integer    query    主页状态。
    - 1：未生效 
    - 2：已生效 
    - 3：已失效 
    - 4：服务号已冻结
```

## 请求示例

1. 执行 `hcloud KooMessage ListPortalInfos --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud KooMessage ListPortalInfos --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "begin_time": "value",
    "end_time": "value",
    "limit": 1,
    "offset": 1,
    "pub_name": "value",
    "state": 1
  }
}
```

```bash
hcloud KooMessage ListPortalInfos --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.portals.[N].portal_id
    string    主页ID。
  data.portals.[N].company_id
    string    企业ID。
  data.portals.[N].company_name
    string    企业名称。
  data.portals.[N].pub_id
    string    服务号ID。
  data.portals.[N].pub_name
    string    服务号名称。
  data.portals.[N].background_img
    string    主页背景图片资源ID。
  data.portals.[N].background_img_url
    string    背景图片URL。
  data.portals.[N].summary
    string    简介。
  data.portals.[N].tels
    string    热线号列表。
    
    > 以JSON列表返回，格式：
    > {"tel": "400-800-8800", "usage": "官方服务电话"}。
  data.portals.[N].fastapps
    string    快应用列表。
    
    > 以JSON列表返回，格式： > {"name": "快应用名称","logo_img": "快应用LOGO图片资源ID", "logo_img_url": "快应用LOGO图片资源URL", "description": "快应用描述","deeplink": "hap://app/fastapp","depend_engine_version": "1040"}。
  data.portals.[N].state
    integer    资源状态。 
    - 1：未生效 
    - 2：已生效 
    - 3：已失效 
    - 4：已冻结
  data.portals.[N].approve_state
    integer    审核状态。 
    - 1：待审核 
    - 2：通过 
    - 3：驳回
  data.portals.[N].online_time
    string    上线时间。
  data.portals.[N].creator
    string    创建人。
  data.portals.[N].create_time
    string    创建时间。
  data.portals.[N].change_reason
    string    修改原因。
  data.page_info.offset
    integer    偏移量，表示从此偏移量开始查询，offset大于等于0。
  data.page_info.limit
    integer    每页显示的条目数量。
  data.page_info.total
    integer    总量。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "page_info": {
    "limit": 1,
    "offset": 0,
    "total": 6
  },
  "portals": [
    {
      "approve_state": 2,
      "background_img": "1498ae10657d46d596697e00c72707dc",
      "background_img_url": "AimSauploadService/4e90259caa274a3db90441d01b1c88c9456789.jpg",
      "company_id": "cf2d298c555e44bf9fafdf5ada0cfc6f",
      "company_name": "轰趴馆",
      "create_time": "2022-06-02T16:16:41Z",
      "creator": "69c4daf2ad9d4792bc40211a1d540fa1",
      "fastapps": "[{\"name\":\"fastapp11012345\",\"logo_img\":\"10318b626df24a2ab02cfdcd659a18ec\",\"logo_img_url\":\"AimSauploadService/9d649d75258e43008ba054bdc1e80c0e20220520-175621(WeLinkPC).jpg\",\"description\":\"一二三四五六七八九零一二三四五六七八九\",\"deeplink\":\"hap://app/fastapp110\",\"depend_engine_version\":\"1040\"}]",
      "online_time": "2022-06-02T16:26:25Z",
      "portal_id": "71233b4208194db991e0ec091f232d5c",
      "pub_id": "7c6df57455a6483884736d6bbec0d6e2",
      "pub_name": "林记小铺",
      "state": 2,
      "summary": "通过华为云主页创建",
      "tels": "[{\"usage\":\"usage1华为\",\"tel\":\"4000-955-988\"}]"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
