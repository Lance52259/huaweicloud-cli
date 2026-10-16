# UpdatePortalInfo


用户对已创建的主页进行信息的修改。

- 云服务：KooMessage（KooMessage）
- 接口版本：v1
- 请求方式：`PUT /v1/aim-sa/portals/{{portal_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --portal_id
    required    string    path    主页ID。
  --background_img
    required    string    body    主页背景图片资源ID。
    >
    分辨率大于等于1440*810，支持jpg、jpeg、bmp、png。参数值为上传智能信息服务号图片资源API返回的resource_id。
  --change_reason
    required    string    body    修改原因。
  --summary
    required    string    body    简介。
  --fastapps.[N].deeplink
    optional    string    body    快应用跳转链接。
  --fastapps.[N].depend_engine_version
    optional    string    body    快应用依赖引擎版本。
    
    > 长度范围为1-50个字符，中文占2个字符，英文占1个字符。
  --fastapps.[N].description
    optional    string    body    快应用描述。
    
    > 长度范围为1-38个字符，中文占2个字符，英文占1个字符。
  --fastapps.[N].logo_img
    optional    string    body    快应用LOGO图片资源ID。
    
    > 图片格式为jpg、bmp、jpeg，分辨率大于等于192*192，大小不超过4M。参数值为上传智能信息服务号图片资源API返回的resource_id。
  --fastapps.[N].name
    optional    string    body    快应用名。
    
    > 长度范围为1-30个字符，中文占2个字符，英文占1个字符。
  --hw_pubs.[N]
    optional    array<string>    body    华为服务号列表。
    
    > 预留，暂未使用。
  --tels.[N].tel
    optional    string    body    电话号码（只能包含数字和”-“，且开头和结尾必须为数字）。
  --tels.[N].usage
    optional    string    body    号码用途。
    
    > 号码用途长度范围为1-30个字符，中文占2个字符，英文占1个字符。
```

## 请求示例

1. 执行 `hcloud KooMessage UpdatePortalInfo --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud KooMessage UpdatePortalInfo --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "background_img": "value",
    "change_reason": "value",
    "fastapps": [
      {
        "deeplink": "value",
        "depend_engine_version": "value",
        "description": "value",
        "logo_img": "value",
        "name": "value"
      }
    ],
    "hw_pubs": [
      {}
    ],
    "summary": "value",
    "tels": [
      {
        "tel": "value",
        "usage": "value"
      }
    ]
  },
  "path": {
    "portal_id": "value"
  }
}
```

```bash
hcloud KooMessage UpdatePortalInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.portal.portal_id
    string    主页ID。
  data.portal.company_id
    string    企业ID。
  data.portal.company_name
    string    企业名称。
  data.portal.pub_id
    string    服务号ID。
  data.portal.pub_name
    string    服务号名称。
  data.portal.background_img
    string    主页背景图片资源ID。
  data.portal.background_img_url
    string    背景图片URL。
  data.portal.summary
    string    简介。
  data.portal.tels
    string    热线号列表。
    
    > 以JSON列表返回，格式：
    > {"tel": "400-800-8800", "usage": "官方服务电话"}。
  data.portal.fastapps
    string    快应用列表。
    
    > 以JSON列表返回，格式： > {"name": "快应用名称","logo_img": "快应用LOGO图片资源ID", "logo_img_url": "快应用LOGO图片资源URL", "description": "快应用描述","deeplink": "hap://app/fastapp","depend_engine_version": "1040"}。
  data.portal.state
    integer    资源状态。 
    - 1：未生效 
    - 2：已生效 
    - 3：已失效 
    - 4：已冻结
  data.portal.approve_state
    integer    审核状态。 
    - 1：待审核 
    - 2：通过 
    - 3：驳回
  data.portal.online_time
    string    上线时间。
  data.portal.creator
    string    创建人。
  data.portal.create_time
    string    创建时间。
  data.portal.change_reason
    string    修改原因。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "portal": {
      "approve_state": 1,
      "background_img": "1d191b06da9a485895e10e48cbc5cccc",
      "background_img_url": "AimSauploadService/ad63cdaa3a044a589bbde7f6a4551111.png",
      "change_reason": "我想修改主页",
      "company_id": "cf2d298c555e44bf9fafdf5ada0ccccc",
      "company_name": "南派餐饮",
      "create_time": "2022-08-08T01:49:29Z",
      "creator": "7139bc07d53240dca88722930485cccc",
      "fastapps": "[{\"name\":\"酷玩\",\"logo_img\":\"d2fe995119584f88be9e9ef53d2ccccc\",\"logo_img_url\":\"AimSauploadService/ccccd328eba84b27ab215122aada398ftest22_192x192 (1).jpg\",\"description\":\"这是一个快应用的描述\",\"deeplink\":\"hap://app/122\",\"depend_engine_version\":\"1\"}]",
      "portal_id": "bcce7e60df6445a592c09ca95dfdcccc",
      "pub_id": "961b0f7d32314b5cb287fc06fe09cccc",
      "pub_name": "服务号名称",
      "state": 1,
      "summary": "测试-欢迎来到酷玩影视",
      "tels": "[{\"usage\":\"加入我们\",\"tel\":\"131****0000\"},{\"usage\":\"联系我们\",\"tel\":\"131****0001\"}]"
    }
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
