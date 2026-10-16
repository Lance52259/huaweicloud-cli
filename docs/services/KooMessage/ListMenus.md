# ListMenus

根据用户提供的过滤条件查询服务号菜单。

- 云服务：KooMessage（KooMessage）
- 接口版本：v1
- 请求方式：`GET /v1/aim-sa/menus`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --limit
    optional    integer    query    每页显示的条目数量。
  --menu_id
    optional    string    query    菜单ID。
  --menu_name
    optional    string    query    一级菜单名称。
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询，offset大于等于0。
  --online_begin_time
    optional    string    query    上线开始时间。格式为：yyyy-MM-ddTHH:mm:ssZ。
  --online_end_time
    optional    string    query    上线结束时间。格式为：yyyy-MM-ddTHH:mm:ssZ。
  --pub_id
    optional    string    query    服务号ID。
  --pub_name
    optional    string    query    服务号名称。
  --state
    optional    integer    query    菜单状态。 
    - 1：未生效 
    - 2：已生效 
    - 3：已失效 
    - 4：服务号已冻结
```

## 请求示例

1. 执行 `hcloud KooMessage ListMenus --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud KooMessage ListMenus --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "limit": 1,
    "menu_id": "value",
    "menu_name": "value",
    "offset": 1,
    "online_begin_time": "value",
    "online_end_time": "value",
    "pub_id": "value",
    "pub_name": "value",
    "state": 1
  }
}
```

```bash
hcloud KooMessage ListMenus --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.data.[N].menu_id
    string    菜单ID。
  data.data.[N].pub_id
    string    服务号ID。
  data.data.[N].pub_name
    string    服务号名称。
  data.data.[N].logo_img
    string    LOGO图片资源ID。
  data.data.[N].logo_url
    string    LOGO图片资源URL。
  data.data.[N].menu.menu_items.[N].name
    string    子菜单名称。
    
    1. 一级菜单名长度和菜单数量有关，具体约束为：
    
       - 当菜单数量为1个时，菜单名长度范围在1-24个字符。
       - 当菜单数量为2个时，菜单名长度范围在1-12个字符。
       - 当菜单数量为3个时，菜单名长度范围在1-8个字符。
    
    2. 二级菜单名长度范围恒为1-16个字符。
    
    > 以上字符区分中英文，一个中文占2个字符，字母和数字占1个字符，且同时生效的一组菜单内名称不能重复。
  data.data.[N].menu.menu_items.[N].action_type
    string    菜单动作类型。
    - OPEN_SUBMENU：打开子菜单
    - OPEN_URL：打开URL
    - CALLING：拨打电话
    - OPEN_APP：打开APP
    - OPEN_QUICK：打开快应用
  data.data.[N].menu.menu_items.[N].content
    string    对应值类型。对应不同action_type值，content含义如下：
    - action_type=OPEN_SUBMENU：不填
    - action_type=OPEN_URL：参数数值为跳转URL
    - action_type=CALLING：参数数值为电话号码
    - action_type=OPEN_APP：参数数值为APP的跳转deeplink
    - action_type=OPEN_QUICK：参数数值为快应用跳转的deeplink
  data.data.[N].menu.menu_items.[N].ext_msg.open_in_browser
    string    打开方式。
    - 0：webView打开 
    - 1：浏览器打开 
    
    > action_type=OPEN_URL必填，其他不填。
  data.data.[N].menu.menu_items.[N].ext_msg.web_title
    string    标题，必填，长度范围为1-20个字符。
    > action_type=OPEN_URL必填，其他不填。
  data.data.[N].menu.menu_items.[N].ext_msg.package_name
    string    app包名，长度范围为1-50个字符。
    > action_type=OPEN_APP必填，其他不填。
  data.data.[N].menu.menu_items.[N].ext_msg.app_id
    string    商家应用的appid，长度范围为0-60个字符。
    > action_type=OPEN_APP必填，其他不填。
  data.data.[N].menu.menu_items.[N].ext_msg.browser_floor_url
    string    兜底url，长度范围为0-1000个字符，支持http/https。
    > action_type=OPEN_APP选填，其他不填。
  data.data.[N].menu.menu_items.[N].ext_msg.depend_engine_ver
    string    依赖的快应用引擎版本号，长度范围为1-50个字符。
    > action_type=OPEN_QUICK必填，其他不填。
  data.data.[N].menu.menu_items.[N].ext_msg.third_service_name
    string    第三方服务名，长度范围为1-50个字符。
    > action_type=OPEN_QUICK或OPEN_APP必填，其他不填。
  data.data.[N].menu_state
    integer    资源状态。 
    - 1：未生效
    - 2：已生效
    - 3：已失效 
    - 4：已冻结
  data.data.[N].approve_state
    integer    审核状态。
    - 1：待审核 
    - 2：通过 
    - 3：驳回
  data.data.[N].online_time
    string    上线时间。格式为：2020-12-12T12:00:00Z。
  data.data.[N].oper_time
    string    最新操作时间。格式为：2020-12-12T12:00:00Z。
  data.data.[N].company_id
    string    企业ID。
  data.data.[N].company_name
    string    企业名称。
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
  "data": {
    "data": [
      {
        "approve_state": 1,
        "create_time": "2022-08-09T13:12:07Z",
        "logo_img": "290e1ecc91f043f08d6549ab1484cccc",
        "logo_url": "AimSauploadService/1c6c742ca1ff485783a377339deb1437image.jpg",
        "menu": {
          "custom_menus": [],
          "menu_items": [
            {
              "action_type": "OPEN_APP",
              "content": "imdada://fe.imdada.cn/static/redirect_to_dada.html?page=1000",
              "ext_msg": {
                "app_id": "10000004",
                "browser_floor_url": "",
                "package_name": "com.dada.mobile.shop.android"
              },
              "name": "APP",
              "sub_menu_items": []
            },
            {
              "action_type": "OPEN_QUICK",
              "content": "hap://app/app.com",
              "ext_msg": {
                "depend_engine_ver": "v8801",
                "third_service_name": "我的服务号"
              },
              "name": "快应用",
              "sub_menu_items": []
            },
            {
              "action_type": "OPEN_SUBMENU",
              "content": "",
              "ext_msg": {},
              "name": "菜单集合",
              "sub_menu_items": [
                {
                  "action_type": "OPEN_URL",
                  "content": "https://huawei.com",
                  "ext_msg": {
                    "open_in_browser": "0",
                    "web_title": "huawei"
                  },
                  "name": "URL"
                },
                {
                  "action_type": "CALLING",
                  "content": "131****0000",
                  "ext_msg": {},
                  "name": "电话联系"
                },
                {
                  "action_type": "OPEN_APP",
                  "content": "imdada://fe.imdada.cn/static/redirect_to_dada.html?page=1000",
                  "ext_msg": {
                    "app_id": "10000001",
                    "browser_floor_url": "",
                    "package_name": "com.dada.mobile.shop.android"
                  },
                  "name": "打开APP1"
                },
                {
                  "action_type": "OPEN_QUICK",
                  "content": "hap://app/App888.com",
                  "ext_msg": {
                    "depend_engine_ver": "vv88801",
                    "third_service_name": "华为服务号08"
                  },
                  "name": "快应用跳转"
                }
              ]
            }
          ]
        },
        "menu_id": "b1323ef35b8f4ee3a6767fa5b6cb4922",
        "menu_name": "菜单集合",
        "menu_state": 1,
        "oper_time": "2022-08-09T13:12:07Z",
        "pub_id": "961b0f7d32314b5cb287fc06fe09cccc",
        "pub_name": "我的服务号"
      }
    ],
    "page_info": {
      "limit": 1,
      "offset": 0,
      "total": 3
    }
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
