# CreatePubInfo

一站式服务号创建。

- 云服务：KooMessage（KooMessage）
- 接口版本：v1
- 请求方式：`POST /v1/aim-sa/unify/pubs`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --menu_request_body.menu.menu_items.[N].action_type
    required    string    body    菜单动作类型。
    - OPEN_SUBMENU：打开子菜单
    - OPEN_URL：打开URL
    - CALLING：拨打电话
    - OPEN_APP：打开APP
    - OPEN_QUICK：打开快应用
  --menu_request_body.menu.menu_items.[N].name
    required    string    body    子菜单名称。
    
    1. 一级菜单名长度和菜单数量有关，具体约束为：
    
       - 当菜单数量为1个时，菜单名长度范围在1-24个字符。
       - 当菜单数量为2个时，菜单名长度范围在1-12个字符。
       - 当菜单数量为3个时，菜单名长度范围在1-8个字符。
    
    2. 二级菜单名长度范围恒为1-16个字符。
    
    > 以上字符区分中英文，一个中文占2个字符，字母和数字占1个字符，且同时生效的一组菜单内名称不能重复。
  --portal_request_body.background_img
    required    string    body    主页背景图片资源ID。
    
    > 分辨率大于等于1440*810，支持jpg、jpeg、bmp、png。参数值为上传智能信息服务号图片资源API返回的resource_id。
  --portal_request_body.summary
    required    string    body    简介。
  --pub_request_body.authorization_files.[N]
    required    array<string>    body    授权证明图片ID，支持jpg、bmp、png和jpeg格式，全部图片总大小不超过4M，最多支持6张。
    
    > 参数值为上传智能信息服务号图片资源API返回的resource_id。
  --pub_request_body.logo_img
    required    string    body    服务号LOGO图片ID。
    
    > 通过上传智能信息服务号图片资源接口上传LOGO图片后获得的图片resource_id。图片要求大于等于240*240且比例相同。
  --pub_request_body.pub_abstract
    required    string    body    服务号简介。
  --pub_request_body.pub_name
    required    string    body    服务号名称。
    
    > 同一个企业下可以相同，不同企业下不能重复。
  --menu_request_body.menu.menu_items.[N].content
    optional    string    body    对应值类型。对应不同action_type值，content含义如下：
    - action_type=OPEN_SUBMENU：不填
    - action_type=OPEN_URL：参数数值为跳转URL
    - action_type=CALLING：参数数值为电话号码
    - action_type=OPEN_APP：参数数值为APP的跳转deeplink
    - action_type=OPEN_QUICK：参数数值为快应用跳转的deeplink
  --menu_request_body.menu.menu_items.[N].ext_msg.app_id
    optional    string    body    商家应用的appid，长度范围为0-60个字符。
    > action_type=OPEN_APP必填，其他不填。
  --menu_request_body.menu.menu_items.[N].ext_msg.browser_floor_url
    optional    string    body    兜底url，长度范围为0-1000个字符，支持http/https。
    > action_type=OPEN_APP选填，其他不填。
  --menu_request_body.menu.menu_items.[N].ext_msg.depend_engine_ver
    optional    string    body    依赖的快应用引擎版本号，长度范围为1-50个字符。
    > action_type=OPEN_QUICK必填，其他不填。
  --menu_request_body.menu.menu_items.[N].ext_msg.open_in_browser
    optional    string    body    打开方式。
    - 0：webView打开 
    - 1：浏览器打开 
    
    > action_type=OPEN_URL必填，其他不填。
  --menu_request_body.menu.menu_items.[N].ext_msg.package_name
    optional    string    body    app包名，长度范围为1-50个字符。
    > action_type=OPEN_APP必填，其他不填。
  --menu_request_body.menu.menu_items.[N].ext_msg.third_service_name
    optional    string    body    第三方服务名，长度范围为1-50个字符。
    > action_type=OPEN_QUICK或OPEN_APP必填，其他不填。
  --menu_request_body.menu.menu_items.[N].ext_msg.web_title
    optional    string    body    标题，必填，长度范围为1-20个字符。
    > action_type=OPEN_URL必填，其他不填。
  --portal_request_body.fastapps.[N].deeplink
    optional    string    body    快应用跳转链接。
  --portal_request_body.fastapps.[N].depend_engine_version
    optional    string    body    快应用依赖引擎版本。
    
    > 长度范围为1-50个字符，中文占2个字符，英文占1个字符。
  --portal_request_body.fastapps.[N].description
    optional    string    body    快应用描述。
    
    > 长度范围为1-38个字符，中文占2个字符，英文占1个字符。
  --portal_request_body.fastapps.[N].logo_img
    optional    string    body    快应用LOGO图片资源ID。
    
    > 图片格式为jpg、bmp、jpeg，分辨率大于等于192*192，大小不超过4M。参数值为上传智能信息服务号图片资源API返回的resource_id。
  --portal_request_body.fastapps.[N].name
    optional    string    body    快应用名。
    
    > 长度范围为1-30个字符，中文占2个字符，英文占1个字符。
  --portal_request_body.hw_pubs.[N]
    optional    array<string>    body    华为服务号列表。
    
    > 预留，暂未使用。
  --portal_request_body.tels.[N].tel
    optional    string    body    电话号码（只能包含数字和”-“，且开头和结尾必须为数字）。
  --portal_request_body.tels.[N].usage
    optional    string    body    号码用途。
    
    > 号码用途长度范围为1-30个字符，中文占2个字符，英文占1个字符。
  --pub_request_body.areas_for_auto_get_port.[N]
    optional    array<string>    body    自动收集端口生效的地区列表。地区取值见《地区名称列表》。
    
    > auto_get_port为1时，该字段有效。不填则默认全国，不允许传入重叠地区。
  --pub_request_body.auto_get_port
    optional    integer    body    是否授权系统自动收集端口。 
    
    - 0：否
    - 1：是
  --pub_request_body.industry
    optional    integer    body    从事行业，默认取服务号所属商家的行业分类。 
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
  --pub_request_body.pub_remark
    optional    string    body    服务号备注。
    
    > 同一个企业下，服务号名称相同时该项必须不同。
  --pub_request_body.signs_for_auto_get_port.[N]
    optional    array<string>    body    自动收集端口使用的签名列表。
    
    > auto_get_port为1时，该字段为必填，每个签名长度为2-18个字符，每个服务号签名不可以重复。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud KooMessage CreatePubInfo --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud KooMessage CreatePubInfo --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "menu_request_body": {
      "menu": {
        "menu_items": [
          {
            "action_type": "OPEN_URL",
            "content": "https://www.xxxx.com",
            "ext_msg": {
              "app_id": "string",
              "browser_floor_url": "string",
              "depend_engine_ver": "string",
              "open_in_browser": "string",
              "package_name": "string",
              "third_service_name": "string",
              "web_title": "string"
            },
            "name": "string"
          }
        ]
      }
    },
    "portal_request_body": {
      "background_img": "2f808aeae54f42b6b60f354d076bb63b",
      "fastapps": [
        {
          "deeplink": "string",
          "depend_engine_version": "string",
          "description": "string",
          "logo_img": "string",
          "name": "string"
        }
      ],
      "hw_pubs": [
        {}
      ],
      "summary": "主页简介",
      "tels": [
        {
          "tel": "string",
          "usage": "string"
        }
      ]
    },
    "pub_request_body": {
      "areas_for_auto_get_port": [
        {}
      ],
      "authorization_files": [
        {}
      ],
      "auto_get_port": 0,
      "industry": 1,
      "logo_img": "718ae5c3add041048ff00b3d00a23852",
      "pub_abstract": "服务号简介",
      "pub_name": "服务号名称",
      "pub_remark": "服务号备注",
      "signs_for_auto_get_port": [
        {}
      ]
    }
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud KooMessage CreatePubInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.data.log_id
    string    服务号申请记录ID。
  data.data.pub_id
    string    服务号ID。
  data.data.menu_id
    string    菜单ID。
  data.data.portal_id
    string    主页ID。
  data.data.pub_name
    string    服务号名称。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "data": {
      "log_id": "14458",
      "menu_id": "b1323ef35b8f4ee3a6767fa5b6cbcccc",
      "portal_id": "71233b4208194db991e0ec091f23cccc",
      "pub_id": "5467ec75eb974f508cee2cee10a7cccc",
      "pub_name": "服务号名称"
    }
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
