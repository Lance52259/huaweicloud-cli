# UpdatePubInfo

支持用户更新服务号信息。

- 云服务：KooMessage（KooMessage）
- 接口版本：v1
- 请求方式：`POST /v1/aim-sa/pubs/{{pub_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --pub_id
    required    string    path    服务号ID。
  --change_reason
    required    string    body    更新原因。
  --areas_for_auto_get_port.[N]
    optional    array<string>    body    自动收集端口生效的地区列表。地区取值见《地区名称列表》。
    
    > auto_get_port为1时，该字段有效。不填则默认全国，不允许传入重叠地区。
  --authorization_files.[N]
    optional    array<string>    body    授权证明图片资源ID，最多支持6张。
  --auto_get_port
    optional    integer    body    自动获取端口。
  --industry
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
  --logo_img
    optional    string    body    服务号LOGO图片资源ID。
    
    > 通过上传智能信息服务号图片资源接口上传LOGO图片后获得的图片resource_id。图片要求大于等于240*240且比例相同。
  --pub_abstract
    optional    string    body    服务号简介。
  --pub_name
    optional    string    body    服务号名称。
  --pub_remark
    optional    string    body    服务号备注。
  --signs_for_auto_get_port.[N]
    optional    array<string>    body    自动收集端口使用的签名列表。
    
    > auto_get_port为1时，该字段为必填，每个签名长度须为2-18个字符，每个服务号签名不可以重复。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud KooMessage UpdatePubInfo --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud KooMessage UpdatePubInfo --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "areas_for_auto_get_port": [
      {}
    ],
    "authorization_files": [
      {}
    ],
    "auto_get_port": 0,
    "change_reason": "修改原因",
    "industry": 1,
    "logo_img": "718ae5c3add041048ff00b3d00a23852",
    "pub_abstract": "修改的服务号简介",
    "pub_name": "修改的服务号名称",
    "pub_remark": "修改的服务号备注",
    "signs_for_auto_get_port": [
      {}
    ]
  },
  "path": {
    "pub_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud KooMessage UpdatePubInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.data.pub_update_log_id
    string    服务号更新记录ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "data": {
      "pub_update_log_id": "10202"
    }
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
