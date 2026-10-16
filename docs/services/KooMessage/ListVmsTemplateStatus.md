# ListVmsTemplateStatus

根据用户提供的过滤条件查询智能信息基础版模板状态列表。
包括：模板ID、模板名称等。

- 云服务：KooMessage（KooMessage）
- 接口版本：v1
- 请求方式：`GET /v1/aim-basic/templates`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --begin_time
    optional    string    query    智能信息基础版模板创建开始时间。 样例为：2019-10-12T07:20:50Z。
    
    > begin_time和end_time必须全部为空或全部不为空，并且begin_time不能大于end_time。
  --end_time
    optional    string    query    智能信息基础版模板创建结束时间。 样例为：2019-10-12T07:20:50Z。
    
    > begin_time和end_time必须全部为空或全部不为空，并且begin_time不能大于end_time。
  --has_param
    optional    boolean    query    智能信息基础版模板是否携带参数，不传查全部模板。
  --limit
    optional    integer    query    每页显示的条目数量。
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询，offset大于等于0。
  --tpl_id
    optional    string    query    智能信息基础版模板ID。
  --tpl_name
    optional    string    query    智能信息基础版模板名称。
  --tpl_type
    optional    string    query    智能信息基础版模板分类。
    - public：公共模板
    - private：个人模板
```

## 请求示例

1. 执行 `hcloud KooMessage ListVmsTemplateStatus --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud KooMessage ListVmsTemplateStatus --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "begin_time": "value",
    "end_time": "value",
    "has_param": true,
    "limit": 1,
    "offset": 1,
    "tpl_id": "value",
    "tpl_name": "value",
    "tpl_type": "value"
  }
}
```

```bash
hcloud KooMessage ListVmsTemplateStatus --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    状态码。
  message
    string    响应信息。
  data.templates.[N].tpl_id
    string    智能信息基础版模板ID。
  data.templates.[N].audit_state
    integer    智能信息基础版审核状态。
    - 0：正常可用
    - 1：审核中
    - 2：审核不通过
    - 3：模板已禁用
    - 4：模板不存在
    - 5：模板已过期
  data.templates.[N].audit_desc
    string    智能信息基础版模板状态的描述，若状态是审核不通过或被禁用，描述表示的是不通过或禁用的原因。
    > 长度不超过 1024 字。
  data.templates.[N].tpl_size
    integer    智能信息基础版模板的大小。
    
    >  单位：字节。
  data.templates.[N].valid_time
    string    模板截止有效日期，格式：yyyy-MM-ddTHH:mm:ssZ，0：表示永久有效。样例：2020-01-31T23:59:59Z。
  data.templates.[N].status_detail.[N].carrier
    string    运营商类型。
    
    - cmcc：中国移动
    - cucc：中国联通
    - ctcc：中国电信
    - oversea：港澳台及国外
    - unknown：未知
  data.templates.[N].status_detail.[N].status
    integer    模板状态：
    - 0：正常可用 
    - 1：审核中 
    - 2：审核不通过 
    - 3：模板已禁用 
    - 4：模板不存在 
    - 5：模板已过期
  data.templates.[N].status_detail.[N].desc
    string    对模板状态的描述。
    
    > 若状态是审核不通过或被禁用，描述表示的是不通过或禁用的原因。
  data.templates.[N].preview_url
    string    智能信息基础版模板预览地址。
  data.templates.[N].tpl_name
    string    智能信息基础版模板名称。
  data.templates.[N].title
    string    智能信息基础版模板主题。
  data.templates.[N].tpl_sign
    string    智能信息基础版模板签名。
  data.templates.[N].create_time
    string    智能信息基础版模板创建时间，格式：yyyy-MM-ddTHH:mm:ssZ。
  data.templates.[N].var_info.[N].name
    string    动参变量占位符名称。
    
    > 格式：#p_N#（N表示第几个参数，与模板文件占位名称保持一致），如：#p_1#。
  data.templates.[N].var_info.[N].type
    string    动参变量类型。
    
    - 类型为文字：txt
    - 类型为图片：jpg/jpeg/png/gif
    - 类型为音频：mp3/wav
    - 类型为视频：mp4/3gp
  data.templates.[N].restags
    string    资源分配标签，取值如下：
    - 三网一般
    - 三网抗诉
    - 单网一般
    - 单网抗诉
  data.page_info.offset
    integer    偏移量，表示从此偏移量开始查询，offset大于等于0。
  data.page_info.limit
    integer    每页显示的条目数量。
  data.page_info.total
    integer    总条数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "page_info": {
      "limit": 20,
      "offset": 0,
      "total": 1
    },
    "templates": [
      {
        "audit_desc": "模板签名被禁用",
        "audit_state": 3,
        "create_time": "2022-07-01T14:58:06Z",
        "preview_url": "https://rcos.800ct.com:57156/preview/27Em/6592288c6f55da18296824f9d806ddab.html",
        "restags": "三网一般",
        "status_detail": [
          {
            "carrier": "cmcc",
            "desc": "正常可用",
            "status": 0
          },
          {
            "carrier": "ctcc",
            "desc": "模板已禁用",
            "status": 3
          },
          {
            "carrier": "cucc",
            "desc": "正常可用",
            "status": 0
          }
        ],
        "tpl_id": "800000001",
        "tpl_name": "测试-正能量",
        "tpl_sign": "华为云",
        "tpl_size": 0,
        "valid_time": "2022-09-29T23:59:59Z",
        "var_info": [
          {
            "name": "#p_1#",
            "type": "txt"
          }
        ]
      }
    ]
  },
  "message": "success",
  "status": "200"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
