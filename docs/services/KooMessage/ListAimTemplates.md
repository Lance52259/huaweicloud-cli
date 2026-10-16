# ListAimTemplates


根据客户提供的过滤条件查询智能信息模板列表。



- 云服务：KooMessage（KooMessage）
- 接口版本：v1
- 请求方式：`GET /v1/aim/templates`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --begin_time
    optional    string    query    模板创建开始时间。样例：2019-10-12T07:20:50Z。
    
    > begin_time和end_time必须全部为空或全部不为空，并且begin_time不能大于end_time。
  --end_time
    optional    string    query    模板创建结束时间。样例：2019-10-12T07:20:50Z。
    
    > begin_time和end_time必须全部为空或全部不为空，并且begin_time不能大于end_time。
  --factory_type
    optional    array<string>    query    厂商类型。
    - HUAWEI：华为
    - XIAOMI：小米
    - OPPO：OPPO
    - MEIZU：魅族
    - VIVO：VIVO
  --has_param
    optional    boolean    query    模板是否携带参数。
    
    - true：是
    - false：否
  --is_only_status
    optional    boolean    query    响应里只返回状态信息，不返回pages和params。
    
    - false：默认值，返回全量信息
    - true：只返回状态信息
  --limit
    optional    integer    query    每页显示的条目数量。
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询，offset大于等于0。
  --tpl_id
    optional    string    query    智能信息模板ID。
  --tpl_name
    optional    string    query    智能信息模板名称。
  --tpl_type
    optional    string    query    模板分类。
    
    - public：查公共模板
    - private：查个人模板
    
    > 不传查全部模板。
```

## 请求示例

1. 执行 `hcloud KooMessage ListAimTemplates --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud KooMessage ListAimTemplates --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "begin_time": "value",
    "end_time": "value",
    "factory_type": [
      "value1"
    ],
    "has_param": true,
    "is_only_status": true,
    "limit": 1,
    "offset": 1,
    "tpl_id": "value",
    "tpl_name": "value",
    "tpl_type": "value"
  }
}
```

```bash
hcloud KooMessage ListAimTemplates --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  templates.[N].tpl_id
    string    智能信息模板ID。
    
    > 智能信息平台生成的模板ID，由9位数字组成。
  templates.[N].tpl_name
    string    智能信息模板名称。
  templates.[N].scene
    string    场景类型。
  templates.[N].tpl_state
    integer    模板状态。 
    - 0：禁用
    - 1：启用
  templates.[N].disable_desc
    string    禁用原因。
  templates.[N].disable_time
    string    禁用时间。样例：1970-01-01T00:00 :00Z。
  templates.[N].audit_state
    integer    审核状态。
    - 0：未提交 
    - 1：审核中 
    - 2：审核通过 
    - 3：审核失败
  templates.[N].audit_desc
    string    审批信息。
  templates.[N].description
    string    短信示例。
    
    >对应创建个人模板API中的入参sms_example。
  templates.[N].creation_time
    string    创建时间。样例为：1970-01-01T00:00:00Z。
  templates.[N].update_time
    string    更新时间。样例为：1970-01-01T00:00:00Z。
  templates.[N].pages
    string    模板页面HTML，JSON格式。
  templates.[N].params.[N].type
    string    参数类型。
    - string：文本
    - integer：数字
  templates.[N].params.[N].name
    string    参数名称。
  templates.[N].params.[N].has_length
    boolean    动态参数是否长度限制。
    - false：不可设置 
    - true：可设置
  templates.[N].params.[N].fix_length
    integer    固定长度。
  templates.[N].params.[N].length_restrict
    boolean    长度限制。
  templates.[N].params.[N].min_length
    integer    最小长度。
  templates.[N].params.[N].max_length
    integer    最大长度。
  templates.[N].factory_info.[N].factory_type
    string    厂商类型。
    
    - HUAWEI：表示华为厂商
    - XIAOMI：表示小米厂商
    - OPPO：表示OPPO厂商
    - VIVO：表示VIVO厂商
    - MEIZU：表示魅族厂商
    - SAMSUNG：表示三星厂商
  templates.[N].factory_info.[N].state
    integer    模板状态。
    
    - 1：激活 
    - 其他：未激活
  templates.[N].factory_info.[N].version
    string    厂商版本
  templates.[N].factory_info.[N].tpl_id
    string    智能信息模板ID
  templates.[N].match_type
    integer    审核状态。
    - 1：短链解析模板
    - 2：文本识别模板
    - 4：一体化模板
  templates.[N].card_id
    string    布局类型。
  templates.[N].sub_type
    integer    sub_type。
  templates.[N].preview_url
    string    模板二维码预览地址。
  page_info.offset
    integer    偏移量，表示从此偏移量开始查询，offset大于等于0。
  page_info.limit
    integer    每页显示的条目数量。
  page_info.total
    integer    总条数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "audit_desc": "审核通过",
  "audit_state": 2,
  "creation_time": "2022-05-23T17:49:00Z",
  "description": "您有一条新消息，测试。",
  "disable_desc": "",
  "disable_time": "1970-01-01T00:00:00Z",
  "factory_info": [
    {
      "factory_type": "HuaWei",
      "state": 1,
      "version": null
    },
    {
      "factory_type": "XiaoMi",
      "state": 1,
      "version": null
    },
    {
      "factory_type": "OPPO",
      "state": 1,
      "version": null
    }
  ],
  "pages": "[{\"typeIndex\":0,\"cardId\":\"com.hbm.redpacket\",\"style\":{\"width\":\"342px\",\"opacity\":1,\"height\":\"456px\"},\"label\":\"主页1\",\"tag\":\"page1\",\"content\":[{\"visible\":true,\"src\":\"https://aim6.oss-cn-beijing.aliyuncs.com/editor_file/redpacketBg.png\",\"h\":456,\"isBgimg\":true,\"type\":\"image\",\"skipReplaceSrc\":true,\"size\":0,\"borderRadius\":0,\"w\":342,\"x\":0,\"y\":0,\"notValid\":true,\"angle\":0,\"style\":{\"padding\":0,\"borderRadius\":0,\"borderWidth\":0,\"borderStyle\":\"none\"},\"z\":0,\"tag\":\"tg0.34403423289983026\",\"locked\":true,\"event\":{\"packageNames\":\"\",\"subject\":\"\",\"navType\":2,\"latitude\":\"\",\"description\":\"\",\"floorType\":0,\"txtButton\":\"\",\"body\":\"\",\"content\":\"\",\"target\":\"\",\"merchantName\":\"\",\"browserFloorUrl\":\"\",\"mode\":0,\"floorUrl\":\"\",\"copyType\":1,\"action\":\"\",\"longitude\":\"\"}},{\"serviceType\":0,\"visible\":false,\"src\":\"https://aim6.oss-cn-beijing.aliyuncs.com/editor_file/defaultImg/defaultImg2.jpg\",\"h\":23,\"type\":\"serviceNumber\",\"serviceName\":\"请选择服务号\",\"skipReplaceSrc\":true,\"borderRadius\":0,\"w\":342,\"x\":0,\"y\":348,\"angle\":0,\"style\":{\"padding\":0,\"borderRadius\":0,\"color\":\"#fff\",\"textAlign\":\"center\",\"borderWidth\":0,\"borderStyle\":\"none\"},\"z\":0,\"tag\":\"tg0.6574206986442455\",\"locked\":true,\"serviceID\":\"\"},{\"visible\":true,\"proportion\":[1,1],\"src\":\"https://aim6.oss-cn-beijing.aliyuncs.com/tpl_file/Montnets/E01/S01/Template/603264561/20220523174859881fILNZn.jpg\",\"bg\":{\"proportion\":[9,5],\"src\":\"https://aim6.oss-cn-beijing.aliyuncs.com/tpl_file/Montnets/E01/S01/Template/610579108/20220523174900022c8XeYT.jpg\",\"w\":342,\"h\":190},\"h\":70,\"type\":\"image\",\"oppobg\":{\"proportion\":[3,4],\"src\":\"https://aim6.oss-cn-beijing.aliyuncs.com/editor_file/redpacketBg-oppo.jpg\",\"w\":342,\"h\":456},\"passItem\":false,\"size\":91289,\"borderRadius\":0,\"w\":70,\"x\":136,\"width\":1024,\"y\":44,\"angle\":0,\"style\":{\"padding\":0,\"borderRadius\":\"70px\",\"borderWidth\":0,\"borderStyle\":\"none\"},\"z\":0,\"tag\":\"tg0.45509392249988934\",\"srcParam\":\"\",\"locked\":true,\"event\":{\"packageNames\":\"\",\"subject\":\"\",\"latitude\":\"\",\"navType\":2,\"floorType\":0,\"description\":\"\",\"txtButton\":\"\",\"body\":\"\",\"content\":\"\",\"browserFloorUrl\":\"\",\"merchantName\":\"\",\"target\":\"https://mbs.boc.cn/v/JzEZb\",\"mode\":0,\"floorUrl\":\"\",\"copyType\":1,\"action\":\"OPEN_BROWSER\",\"longitude\":\"\"},\"isBg\":0,\"height\":1024},{\"visible\":true,\"h\":23,\"title\":\"true\",\"type\":\"text\",\"textMaxlength\":36,\"passItem\":false,\"textOPPOLength\":24,\"w\":342,\"x\":0,\"y\":128,\"angle\":0,\"z\":2,\"style\":{\"backgroundColor\":\"transparent\",\"fontFamily\":\"微软雅黑\",\"color\":\"#ffffff\",\"textAlign\":\"center\",\"letterSpacing\":0,\"fontSize\":\"14px\",\"textDecoration\":\"none\",\"lineHeight\":1.5,\"boxSizing\":\"border-box\",\"fontStyle\":\"normal\",\"opacity\":1,\"fontWeight\":\"700\"},\"tag\":\"tg0.42763825585357296\",\"text\":\"中行送您最高20元话费券\",\"placeholder\":\"编辑名称，最多显示18个字\",\"locked\":true,\"event\":{}},{\"visible\":true,\"h\":40,\"type\":\"text\",\"textMaxlength\":22,\"passItem\":false,\"w\":342,\"x\":0,\"y\":196,\"angle\":0,\"z\":2,\"style\":{\"backgroundColor\":\"transparent\",\"fontFamily\":\"微软雅黑\",\"color\":\"#ffffff\",\"textAlign\":\"center\",\"letterSpacing\":0,\"fontSize\":\"24px\",\"textDecoration\":\"none\",\"lineHeight\":1.5,\"boxSizing\":\"border-box\",\"fontStyle\":\"normal\",\"opacity\":1,\"fontWeight\":\"700\"},\"divTextAreaTitle\":\"true\",\"tag\":\"tg0.04688490460114725\",\"text\":\"话费+签到双重福利红包\",\"placeholder\":\"编辑文本，最多11个字\",\"locked\":true,\"event\":{}},{\"visible\":true,\"h\":69,\"type\":\"text\",\"textMaxlength\":108,\"passItem\":false,\"textOPPOLength\":76,\"w\":280,\"x\":31,\"y\":236,\"angle\":0,\"z\":2,\"style\":{\"backgroundColor\":\"transparent\",\"fontFamily\":\"微软雅黑\",\"color\":\"#ffffff\",\"textAlign\":\"center\",\"letterSpacing\":0,\"fontSize\":\"14px\",\"textDecoration\":\"none\",\"lineHeight\":1.5,\"boxSizing\":\"border-box\",\"fontStyle\":\"normal\",\"opacity\":1,\"fontWeight\":\"700\"},\"divTextAreaContent\":\"true\",\"tag\":\"tg0.7916708792687688\",\"text\":\"登录手机银行首页-搜索-热门活动参加签到活动赢最高20元话费券！-测试\",\"placeholder\":\"编辑文本，最多显示54个字。编辑文本，最多显示54个字。编辑文本，最多显示54个字。\",\"locked\":true,\"event\":{}},{\"visible\":true,\"pageTitle\":\"\",\"h\":40,\"type\":\"button\",\"target\":\"\",\"passItem\":false,\"w\":202,\"x\":70,\"y\":381,\"angle\":0,\"action\":\"OPEN_APP\",\"z\":3,\"style\":{\"padding\":0,\"backgroundColor\":\"#ff9800\",\"color\":\"#ffffff\",\"textAlign\":\"center\",\"letterSpacing\":0,\"textDecoration\":\"none\",\"boxSizing\":\"border-box\",\"fontStyle\":\"normal\",\"fontFamily\":\"微软雅黑\",\"borderRadius\":\"32px\",\"borderWidth\":0,\"fontSize\":\"16px\",\"opacity\":1,\"borderStyle\":\"none\",\"fontWeight\":\"normal\"},\"tag\":\"tg0.6309152129863151\",\"text\":\"立即领取\",\"locked\":true,\"thirdService\":\"\",\"event\":{\"packageNames\":\"\",\"subject\":\"\",\"navType\":2,\"latitude\":\"\",\"description\":\"\",\"floorType\":0,\"txtButton\":\"\",\"body\":\"\",\"content\":\"\",\"target\":\"https://mbs.boc.cn/v/JzEZb\",\"merchantName\":\"\",\"browserFloorUrl\":\"\",\"mode\":0,\"floorUrl\":\"\",\"copyType\":1,\"action\":\"OPEN_BROWSER\",\"longitude\":\"\"},\"maxLength\":9}]}]",
  "params": [],
  "scene": "测试模板",
  "tpl_id": "600000001",
  "tpl_name": "测试-中行签到",
  "tpl_state": 1,
  "update_time": "2022-05-23T19:29:14Z"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
