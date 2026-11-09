# UpdateMenu


支持用户修改所属企业的指定菜单。

- 云服务：KooMessage（KooMessage）
- 接口版本：v1
- 请求方式：`PUT /v1/aim-sa/menus/{{menu_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --menu_id
    required    string    path    菜单ID。
  --change_reason
    required    string    body    修改原因。
  --menu.menu_items.[N].action_type
    required    string    body    菜单动作类型。
    - OPEN_SUBMENU：打开子菜单
    - OPEN_URL：打开URL
    - CALLING：拨打电话
    - OPEN_APP：打开APP
    - OPEN_QUICK：打开快应用
  --menu.menu_items.[N].name
    required    string    body    子菜单名称。
    
    1. 一级菜单名长度和菜单数量有关，具体约束为：
    
       - 当菜单数量为1个时，菜单名长度范围在1-24个字符。
       - 当菜单数量为2个时，菜单名长度范围在1-12个字符。
       - 当菜单数量为3个时，菜单名长度范围在1-8个字符。
    
    2. 二级菜单名长度范围恒为1-16个字符。
    
    > 以上字符区分中英文，一个中文占2个字符，字母和数字占1个字符，且同时生效的一组菜单内名称不能重复。
  --menu.menu_items.[N].content
    optional    string    body    对应值类型。对应不同action_type值，content含义如下：
    - action_type=OPEN_SUBMENU：不填
    - action_type=OPEN_URL：参数数值为跳转URL
    - action_type=CALLING：参数数值为电话号码
    - action_type=OPEN_APP：参数数值为APP的跳转deeplink
    - action_type=OPEN_QUICK：参数数值为快应用跳转的deeplink
  --menu.menu_items.[N].ext_msg.app_id
    optional    string    body    商家应用的appid，长度范围为0-60个字符。
    > action_type=OPEN_APP必填，其他不填。
  --menu.menu_items.[N].ext_msg.browser_floor_url
    optional    string    body    兜底url，长度范围为0-1000个字符，支持http/https。
    > action_type=OPEN_APP选填，其他不填。
  --menu.menu_items.[N].ext_msg.depend_engine_ver
    optional    string    body    依赖的快应用引擎版本号，长度范围为1-50个字符。
    > action_type=OPEN_QUICK必填，其他不填。
  --menu.menu_items.[N].ext_msg.open_in_browser
    optional    string    body    打开方式。
    - 0：webView打开 
    - 1：浏览器打开 
    
    > action_type=OPEN_URL必填，其他不填。
  --menu.menu_items.[N].ext_msg.package_name
    optional    string    body    app包名，长度范围为1-50个字符。
    > action_type=OPEN_APP必填，其他不填。
  --menu.menu_items.[N].ext_msg.third_service_name
    optional    string    body    第三方服务名，长度范围为1-50个字符。
    > action_type=OPEN_QUICK或OPEN_APP必填，其他不填。
  --menu.menu_items.[N].ext_msg.web_title
    optional    string    body    标题，必填，长度范围为1-20个字符。
    > action_type=OPEN_URL必填，其他不填。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud KooMessage UpdateMenu --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud KooMessage UpdateMenu --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "change_reason": "string",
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
  "path": {
    "menu_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud KooMessage UpdateMenu --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.menu_id
    string    菜单ID。
  data.log_id
    string    操作记录ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "log_id": "6766",
    "menu_id": "34cffce987e64757bb9b711895714692"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
