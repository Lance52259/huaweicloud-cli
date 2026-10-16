# SMN（SMN）错误码

该文件为云服务 SMN 全部操作的公共错误码表，各操作文档的"常见错误码"均引用本文件。

| 错误码 | HTTP状态码 | 说明 | 处理建议 |
| --- | --- | --- | --- |
| SMN.0190 | 200 | endpoint已存在。 | 该endpoint在列表中已经存在。 |
| SMN.0002 | 400 | 参数：name无效。 | 请输入有效的topic名称 |
| SMN.0003 | 400 | 参数：displayname无效。 | 请输入有效的topic显示名 |
| SMN.0005 | 400 | 参数：topic_urn无效 | 请输入有效的topic_urn参数。 |
| SMN.0011 | 400 | 参数：protocol无效。 | 请输入正确的协议类型 |
| SMN.0012 | 400 | 参数：endpoint无效。 | 请输入正确格式的终端。 |
| SMN.0014 | 400 | 参数：SubscriptionUrn 无效。 | 请输入有效的subscription_urn。 |
| SMN.0015 | 400 | 参数：offset or limit无效。 | 请输入有效的offset和limit |
| SMN.0017 | 400 | 参数：remark无效。 | 请输入有效的remark参数 |
| SMN.0019 | 400 | 生成器异常。 | 如遇到请联系技术支持。 |
| SMN.0021 | 400 | 消息结构无效。 | 请输入有效的message_structure参数 |
| SMN.0024 | 400 | 参数： content无效。 | 请输入有效的content参数。 |
| SMN.0025 | 400 | 模板已经存在。 | 请不要重复创建相同的模板 |
| SMN.00290 | 400 | SubscriberUrn不可用。 | 检查SubscriberUrn是否正确。 |
| SMN.0031 | 400 | 参数：template_id 无效。 | 请输入有效的template_id参数。 |
| SMN.0032 | 400 | 参数：message_template_name 无效。 | 请输入有效的message_template_name参数。 |
| SMN.0033 | 400 | 参数：push_policy 无效。 | 请输入有效的push_policy参数。 |
| SMN.0034 | 400 | 参数：subscription_auth_policy 无效。 | 请输入有效的subscription_auth_policy参数。 |
| SMN.0035 | 400 | 参数：validation_policy 无效。 | 请输入有效的validation_policy参数。 |
| SMN.0036 | 400 | 参数：xdomain_type 无效。 | 请输入有效的xdomain_type参数。 |
| SMN.0038 | 400 | 参数：tag无效。 | 请输入有效的tag参数。 |
| SMN.0042 | 400 | 参数：message_template_name无效。 | 请输入有效的message_template_name参数。 |
| SMN.0043 | 400 | 参数：subscription无效。 | 请输入有效的subscription参数。 |
| SMN.0044 | 400 | 模板数量超过限制。 | 消息模板数量超过限制。每个用户可以创建100个消息模板。 |
| SMN.0046 | 400 | 参数：attribute_name无效。 | 输入有效的attribute_name。 |
| SMN.0048 | 400 | 参数：access_policy无效。 | 请输入有效的access_policy值。 |
| SMN.0049 | 400 | 参数：access_policy版本无效。 | 请输入access policy 规范的版本。 |
| SMN.0050 | 400 | 参数：access_policy id无效。 | 请输入有效的access_policy id值。 |
| SMN.0051 | 400 | 参数：access_policy statement无效。 | 请输入有效的access_policy statement值。 |
| SMN.0052 | 400 | 参数：access_policy statement id无效。 | 请输入有效的access_policy statement id值。 |
| SMN.0053 | 400 | 参数：access_policy statement resource无效。 | 请输入有效的access_policy statement resource值。 |
| SMN.0054 | 400 | 参数：access_policy statement effect无效。 | 请输入有效的access_policy statement effect值。 |
| SMN.0055 | 400 | 参数：access_policy statement action无效。 | 请输入有效的access_policy statement action值。 |
| SMN.0056 | 400 | 参数：access_policy statement principle无效。 | 请输入有效的access_policy statement principle值。 |
| SMN.0058 | 400 | 参数：access_policy statement condition无效。 | 请输入有效的access_policy statement condition值。 |
| SMN.0059 | 400 | 参数：job_id无效。 | 如遇到请联系技术支持。 |
| SMN.0061 | 400 | 参数：Service name无效。 | 如遇到请联系技术支持。 |
| SMN.0062 | 400 | 参数：Show name无效。 | 如遇到请联系技术支持。 |
| SMN.0066 | 400 | 参数：系统参数名称无效。 | 如遇到请联系技术支持。 |
| SMN.0067 | 400 | 参数：系统参数值无效。 | 如遇到请联系技术支持。 |
| SMN.0072 | 400 | 参数：service无效。 | 请输入有效的service参数。 |
| SMN.0073 | 400 | 参数:action无效。 | 请输入有效的action参数。 |
| SMN.0074 | 400 | 添加权限失败。 | 如遇到请联系技术支持。 |
| SMN.0077 | 400 | 参数：status无效。 | 请输入有效的status参数。 |
| SMN.0080 | 400 | 参数：sign_id无效。 | 请输入有效的sign_id参数。 |
| SMN.0081 | 400 | 参数：sign_name无效。 | 请输入有效的sign_name参数，签名只能由中文、英文字母和数字组成，长度为2到8个字符。 |
| SMN.0082 | 400 | remark参数超过长度限制。 | 请输入有效的remark参数。 |
| SMN.0087 | 400 | 短信签名未被审批通过。 | 请输入已经审批通过的签名。 |
| SMN.0090 | 400 | 无效的domain_id。 | 请输入有效的domain_id。获取方法请参见获取项目ID。 |
| SMN.0092 | 400 | 参数：kafka_id无效。 | 如遇到请联系技术支持。 |
| SMN.0093 | 400 | 参数：address_list无效。 | 如遇到请联系技术支持。 |
| SMN.0094 | 400 | 队列参数类型无效。 | 如遇到请联系技术支持。 |
| SMN.0095 | 400 | 队列参数统计数量无效。 | 如遇到请联系技术支持。 |
| SMN.0097 | 400 | names参数无效。 | 如遇到请联系技术支持。 |
| SMN.0100 | 400 | 参数：event_type无效。 | 请输入有效的event_type参数。 |
| SMN.0102 | 400 | 参数：message_id无效。 | 请输入有效的message_id参数。 |
| SMN.0103 | 400 | start_time参数值无效。 | 请输入有效的start_time参数。 |
| SMN.0104 | 400 | end_time参数值无效。 | 请输入有效的end_time参数。 |
| SMN.0108 | 400 | 参数：type无效。 | 请输入有效的type参数。 |
| SMN.0110 | 400 | 参数：start_date无效。 | 请输入有效的start_date参数。 |
| SMN.0112 | 400 | 参数：end_date无效。 | 请输入有效的end_date参数。 |
| SMN.0113 | 400 | 开始时间和结束时间必须在过去3个月内。 | 开始时间和结束时间必须在过去3个月内。 |
| SMN.0114 | 400 | 结束时间必须大于开始时间。 | 结束时间必须大于开始时间。 |
| SMN.0115 | 400 | 参数：application name无效。 | 请输入有效的application name。 |
| SMN.0118 | 400 | 证书错误。 | 请输入有效证书。 |
| SMN.0121 | 400 | 具有相同名称但属性不同的应用程序已存在。 | 请输入有效的application名称 |
| SMN.0123 | 400 | 参数：application_urn无效。 | 请输入有效的application_urn参数。 |
| SMN.0124 | 400 | 参数：application_attributes无效。 | 请输入有效的attributes参数。 |
| SMN.0126 | 400 | Content类型错误。 | 如遇到请联系技术支持。 |
| SMN.0129 | 400 | 证书类型错误。 | 如遇到请联系技术支持。 |
| SMN.0132 | 400 | user_data无效。 | 请输入有效的user_data。 |
| SMN.0133 | 400 | device_token已存在。 | device_token不能重复创建 |
| SMN.0134 | 400 | endpoint_urn无效。 | 请输入有效的endpoint_urn。 |
| SMN.0135 | 400 | endpoint不存在。 | 请使用存在的endpoint |
| SMN.0136 | 400 | enabled无效。 | 请输入有效的enabled参数。 |
| SMN.0137 | 400 | application_urn无效。 | 请输入有效的application_urn参数。 |
| SMN.0140 | 400 | 配置发送消息失败回调事件的topic_urn无效。 | 配置发送消息失败回调事件的topic_urn无效，请输入有效的topic_urn。 |
| SMN.0141 | 400 | 配置发送消息失败回调事件的topic_urn不存在。 | 配置发送消息失败回调事件的topic_urn不存在，请输入有效的topic_urn。 |
| SMN.0142 | 400 | 配置发送消息成功回调事件的topic_urn无效。 | 配置发送消息成功回调事件的topic_urn无效，请输入有效的topic_urn。 |
| SMN.0143 | 400 | 配置发送消息成功回调事件的topic_urn不存在。 | 配置发送消息成功回调事件的topic_urn不存在，请输入有效的topic_urn。 |
| SMN.0144 | 400 | 配置回复消息回调事件的topic_urn无效。 | 配置回复消息回调事件的topic_urn无效，请输入有效的topic_urn。 |
| SMN.0145 | 400 | 配置回复消息回调事件的topic_urn不存在。 | 配置回复消息回调事件的topic_urn不存在，请输入有效的topic_urn。 |
| SMN.0148 | 400 | 参数：user_id无效。 | 请输入有效的user_id参数。 |
| SMN.0150 | 400 | 使用贵公司的证书完成实名注册。 | 如遇到请联系技术支持。 |
| SMN.0151 | 400 | 不能是推广类消息签名。 | 请输入通知验证码类短信签名。 |
| SMN.0152 | 400 | 分配的短信模板数量已达限额。 | 创建的短信模板超过限额，每个用户可以创建100个短信模板。 |
| SMN.0155 | 400 | 参数：sms_template_type无效。 | 请输入有效的sms_template_type，请参见创建短信模板。 |
| SMN.0156 | 400 | 参数：sms_template_name无效。 | 请输入有效的sms_template_name，请参见创建短信模板。 |
| SMN.0157 | 400 | 参数：sms_template_content无效。 | 请输入有效的sms_template_content，请参见创建短信模板。 |
| SMN.0159 | 400 | 终端数量已达配额。 | 发送号码个数超过限额，手机号码个数不能超过1000。 |
| SMN.0160 | 400 | endpoint无效。 | 请输入有效的endpoint。 |
| SMN.0161 | 400 | 短信模板ID无效。 | 请输入有效的sms_template_id。 |
| SMN.0188 | 400 | 短信模板类型无效。 | 当前的短信模板类型不存在，必须是推广模板。 |
| SMN.0189 | 400 | 获取查看sms消息模板功能所需的证书失败。 | 如遇到请联系技术支持。 |
| SMN.0191 | 400 | 公司名称无效。 | 如遇到请联系技术支持。 |
| SMN.0192 | 400 | 公司证书无效。 | 如遇到请联系技术支持。 |
| SMN.0204 | 400 | 推广短信末尾必须包含取消订阅的方式，例如, 通过回复 "TD" 或 "T"。 | 在推广短信内容末尾必须包含退订方式，比如在内容末尾添加“退订回TD”。 |
| SMN.0215 | 400 | sms 消息签名 id 与 sms 消息模板内容中的签名名称不匹配。 | 请传入与sms_template_content内容中的签名名称一致的签名ID。 |
| SMN.0216 | 400 | 模板内容不包括任何有效的 sms 消息签名。 | 请在内容填入有效的签名。 |
| SMN.0217 | 400 | 模板内容不包括任何 sms 消息签名。 | sms_template_content内容必须要包含有效的签名名称，如【XX商城】。 |
| SMN.0224 | 400 | 短信模板因关联签名删除已失效。 | 请传入有效的sms_template_id。 |
| SMN.0227 | 400 | 消息中包含敏感关键词。 | 当前传入的message中包含敏感关键词，请根据返回提示修改message内容。 |
| SMN.0230 | 400 | 参数title无效。 | 请输入合法的title参数 |
| SMN.0261 | 400 | 请检查账户余额是否充足，如余额不足请尽快充值。 | 请检查账户余额是否充足，如余额不足请尽快充值。 |
| SMN.0001 | 403 | 没有请求资源的权限。 | 添加相应的权限 |
| SMN.0004 | 403 | 主题数量超过限制。 | topic数量超过了限制，每个用户可以最多创建3000个主题。 |
| SMN.0007 | 403 | 订阅数量超过限制。 | 每个主题最多支持10000个订阅者。 |
| SMN.0008 | 403 | 参数： subject无效。 | 请输入有效的subject参数。 |
| SMN.0009 | 403 | 参数：message无效。 | 请输入有效的message参数 |
| SMN.0022 | 403 | 参数：token无效。 | 请输入有效token。 |
| SMN.00308 | 403 | 策略不允许执行。 | 请检查SMN权限。 |
| SMN.0047 | 403 | 参数：value 超出最大长度。 | 请输入有效的 value值 |
| SMN.0057 | 403 | SMS消息的数量超过了限制。 | 短信直发时，同一个手机号码限制1小时内最多发送60条短信，12小时最多发200条短信。 |
| SMN.0065 | 403 | 邮件的数量超过了限制。 | 如遇到请联系技术支持。 |
| SMN.0069 | 403 | 订阅内部终端未授权。 | 检查http(s)终端地址，请填写正确的https(s)终端地址。 |
| SMN.0070 | 403 | 没有请求资源的权限。操作受限。 | 请检查余额是否充足，余额不足请尽快充值。如未解决，请联系客服技术支持。 |
| SMN.0071 | 403 | 没有请求资源的权限。角色被挂起。 | 请检查账号是否被挂起冻结。 |
| SMN.0075 | 403 | 参数： 标签数过多。 | 超过消息模板的最大非重复标签数，模板内容中允许最多90个不重复的标签。 |
| SMN.0078 | 403 | 已达到订阅的最大数量。 | 订阅者列表超过数量限制。 |
| SMN.0083 | 403 | 请先完成实名认证。 | 如遇到请联系技术支持。 |
| SMN.0086 | 403 | 分配给 sms 消息签名的数字已达限额。 | 创建签名超过限额，您最多可以创建10个短信签名。 |
| SMN.0099 | 403 | SMN服务未被授权将消息发送到此队列。 | 请在该队列策略里面授权smn服务相关权限。 |
| SMN.0116 | 403 | 平台暂不支持。 | 该平台暂不支持。 |
| SMN.0117 | 403 | 证书类型暂不支持。 | 该证书类型暂不支持。 |
| SMN.0119 | 403 | UTF-8编码的platform_principle不得超过8192bytes。 | 请输入有效platform_principle参数，不超过8192bytes，且为UTF-8编码。 |
| SMN.0120 | 403 | platform_credential不超过8192bytes，且为UTF-8编码。 | 请输入有效platform_credential参数，不超过8192bytes，且为UTF-8编码。 |
| SMN.0127 | 403 | 文件过大。 | 如遇到请联系技术支持。 |
| SMN.0128 | 403 | 密码为空。 | 如遇到请联系技术支持。 |
| SMN.0131 | 403 | token无效。 | 请输入有效的token。 |
| SMN.0147 | 403 | 只有使用证书进行身份验证的企业用户才能创建消息签名。 | 如遇到请联系技术支持。 |
| SMN.0153 | 403 | 只有企业用户才能创建短信模板。 | 请完成企业身份认证。 |
| SMN.0154 | 403 | 只有使用证书进行身份验证的企业用户才能创建短信模板。 | 如遇到请联系技术支持。 |
| SMN.0165 | 403 | 参数:tenant_token无效。 | 请输入有效的tenant_token参数。 |
| SMN.0195 | 403 | 请先完成实名认证。 | 请进行实名认证。 |
| SMN.0228 | 403 | 当前接口没有使用权限，如需使用请联系客服申请。 | 当前接口目前没有权限访问，如需使用请联系技术支持申请。 |
| SMN.0006 | 404 | 未查询到该主题。 | topic不存在。 |
| SMN.0013 | 404 | 查询不到订阅资源。 | 请使用正确的订阅资源 |
| SMN.0027 | 404 | 找不到模板。 | 请使用存在的模板。 |
| SMN.0045 | 404 | 未查询到attribute 。 | 请使用存在的属性。 |
| SMN.0060 | 404 | 查询不到Job 。 | 如遇到请联系技术支持。 |
| SMN.0063 | 404 | 找不到云服务。 | 如遇到请联系技术支持。 |
| SMN.0068 | 404 | 找不到系统参数。 | 如遇到请联系技术支持。 |
| SMN.0076 | 404 | 默认消息模板不存在。 | 请先创建一个default模板。 |
| SMN.0084 | 404 | 找不到SMS短信签名。 | 请输入已经审批通过的签名。 |
| SMN.0091 | 404 | 不存在默认系统消息模板。 | 请先创建一个默认模板。 |
| SMN.0096 | 404 | 找不到Kafka。 | 如遇到请联系技术支持。 |
| SMN.0101 | 404 | 函数在functiongraph服务中不存在。 | 请检查functiongraph终端是否输入正确。 |
| SMN.0109 | 404 | 找不到参数start_date。 | 请输入有效的start_date参数，不能为空。 |
| SMN.0111 | 404 | 找不到参数end_date。 | 请输入有效的end_date参数，不能为空。 |
| SMN.0122 | 404 | 找不到应用程序。 | 请输入有效的application名称 |
| SMN.0125 | 404 | 终端不存在。 | 请输入存在的application endpoint |
| SMN.0130 | 404 | 平台不存在。 | 请输入有效的application_urn。 |
| SMN.0162 | 404 | 短信模板不存在。 | 短信模板不存在，请输入有效的短信模板。 |
| SMN.0167 | 404 | 手机号码不存在。 | 用户注册的手机号码不存在。 |
| SMN.0168 | 404 | 邮件地址不存在。 | 用户注册的邮件地址不存在。 |
| SMN.00359 | 429 | 主题发布超过流控限制。 | 请稍后重试。 |
| SMN.00362 | 429 | 主题发布超过全局流控限制。 | 请稍后重试。 |
| SMN.0016 | 500 | 数据库异常。 | 如遇到请联系技术支持。 |
| SMN.0018 | 500 | 服务内部错误。 | 如遇到请联系技术支持。 |
| SMN.0089 | 500 | BSS系统中出现错误。请稍后再试。 | 如遇到请联系技术支持。 |
| SMN.0158 | 500 | 上传文件失败。 | 如遇到请联系技术支持。 |

