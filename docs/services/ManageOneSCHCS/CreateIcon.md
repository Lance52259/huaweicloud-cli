# CreateIcon

在定义产品、修改产品页面上创建图标。
1. 可以使用该接口创建图标，配合修改产品接口，修改产品的图标
接口请求示例如下：
创建图标请求如下：
{
  "file_name": "testiconname",
  "image_content": "图片转base64字符串"
}
创建图标响应如下：
{
  "id": "图标id",
  "create_vdc_id": "all"
}
修改产品图标请求如下：
{
  "name": "{\"zh_CN\":\"testiconm\",\"en_US\":\"testiconm\"}",
  "description": "{\"zh_CN\":\"description\",\"en_US\":\"description\"}",
  "icon_id": "图标id"
}


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`POST /rest/product/v3.0/icons`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    optional    string    header    操作发生时的语言环境，中文是zh-cn，英文是en-us。
  --file_name
    required    string    body    图标名称。
  --image_content
    required    string    body    图标内容，base64格式的字符串。
```

## 请求示例

```bash
hcloud ManageOneSCHCS CreateIcon --cli-profile=profileName --file_name=value --image_content=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "create_vdc_id": "product_vdc1",
  "id": "fde1d900ab1b4572bb5a9541de6beb41"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
