# OCR（OCR）错误码

该文件为云服务 OCR 全部操作的公共错误码表，各操作文档的"常见错误码"均引用本文件。

| 错误码 | HTTP状态码 | 说明 | 处理建议 |
| --- | --- | --- | --- |
| AIS.0101 |  | 输入参数不符合规范 | 请检查输入参数是否正确。出现此报错可能原因如下：
  1、image、url参数为二选一，请勿同时填写。填写时注意格式规范。
  2、功能开关true、false拼写错误。
  3、传参时中英文字符错误。
具体参数格式参见各API的请求参数说明。 |
| AIS.0102 |  | 图片格式不支持，或image参数值不是base64编码字符串。 | 请检查输入图片格式，图片的约束限制请参见[约束与限制](https://support.huaweicloud.com/productdesc-ocr/ocr_01_0006.html)。 |
| AIS.0103 |  | 图片尺寸不满足要求 | 请检查图片尺寸，图片的约束限制请参见[约束与限制](https://support.huaweicloud.com/productdesc-ocr/ocr_01_0006.html)。 |
| AIS.0104 |  | 非支持的图片类型或图片质量差 | 请检查图片类型与图片质量，图片的约束限制请参见[约束与限制](https://support.huaweicloud.com/productdesc-ocr/ocr_01_0006.html)。 |
| ModelArts.0203 |  | 无效Token，无法解析 | 请检查Token是否正确。 |
| ModelArts.4105 |  | 1.请求body体json格式不对 
 2.获取用户临时AK，SK失败 | 1.请检查请求body体json格式。
 2.请联系技术支持人员（如果有使用OBS，请先前往[文字识别控制台](https://console.huaweicloud.com/ocr/?region=cn-north-4&locale=zh-cn#/ocr/overview)检查服务是否授权）。 |
| ModelArts.4106 |  | 用户帐号受限 | 请检查用户资源状态。帐号受限原因请参考[帐号中心相关描述](https://support.huaweicloud.com/account_faq/faq_bi_0011.html)。 |
| ModelArts.4201 |  | 请求url中需要包含服务ID | 访问的地址不正确，没有服务Id信息。请检查请求url中的服务ID。 |
| ModelArts.4202 |  | 请求url格式不合法 | 请检查请求url格式，具体的URL信息请在各接口的[API](https://support.huaweicloud.com/api-ocr/ocr_03_0014.html)页面中URL下查看。 |
| ModelArts.4204 |  | 没有订阅该API | 1、请前往[文字识别控制台](https://console.huaweicloud.com/ocr/?region=cn-north-4&locale=zh-cn#/ocr/overview)检查调用的API是否已开通。如OCR服务控制台对应API下的开通状态显示未开通，请在操作栏采用购买套餐包或开通服务的方式开通所需API服务，同时注意服务开通的区域。
2、如已开通服务，请检查开通服务的区域（或帐号）与调用服务的区域（或帐号）是否一致。例如采用API Explore的方式，对控制台下开通服务所对应的区域（控制台左上角）与API Explore实际调用区域（*Region）是否一致。 |
| ModelArts.4506 |  | 子服务不存在 | 请联系华为云支持人员。 |
| ModelArts.4508 |  | 服务未启动 | 请联系华为云支持人员。 |
| ModelArts.4601 |  | 外网下载地址不合法 | 请检查输入的图片url下载地址参数格式，包括是否包含中文字符以及是否符合目前支持的公网和OBS提供的url格式,具体的图片URI信息请在各接口的[API](https://support.huaweicloud.com/api-ocr/ocr_03_0014.html)页面中url参数下查看。 |
| ModelArts.4603 |  | 下载外网URL文件失败 | 请检查当前网络状态以及输入的图片URL格式，url参数公网目前支持http/https url的格式，具体的图片URI信息请在各接口的[API](https://support.huaweicloud.com/api-ocr/ocr_03_0014.html)页面中url参数下查看。 |
| ModelArts.4702 |  | 查询OBS委托失败 | 请检查是否已开通服务的OBS委托。如果想要使用存储在对象存储服务（OBS）上的数据，需要服务授权文字识别服务访问所在帐号的OBS。可通过点击[文字识别控制台](https://console.huaweicloud.com/ocr/?region=cn-north-4&locale=zh-cn#/ocr/overview)上方的使用说明中的“服务授权”进行授权。。 |
| ModelArts.4703 |  | OBS地址不合法 | 请检查OBS地址，具体的访问url地址格式请参见OBS桶[使用限制](https://support.huaweicloud.com/productdesc-obs/obs_03_0360.html)下的访问规则。 |
| ModelArts.4704 |  | 获取OBS文件失败 | 请检查OBS文件。 |
| ModelArts.4705 |  | OBS文件大小超限 | 请检查OBS文件大小，请使用符合服务大小限制的文件作为输入，具体图片上传OBS的限制请参见[使用限制](https://support.huaweicloud.com/productdesc-obs/obs_03_0360.html)下的上传对象要求。 |
| ModelArts.4706 |  | OBS文件不存在 | 请检查OBS桶内对应的文件是否存在。可通过[OBS控制台](https://console.huaweicloud.com/console/?agencyId=2373ff4d2b2646feb96cec99fe07e568&region=cn-north-4&locale=zh-cn#/obs/manager/buckets)下的桶列表选择对应文件所在的OBS桶，并在OBS桶的对象内查询服务调用的文件是否存在。 |
| ModelArts.6201 |  | 用户账户被冻结 | 请检查账户是否被冻结。请检查账户余额并完成充值。 |
| APIG.0301 |  | IAM身份验证信息不正确：1、decrypt token fail：token解析失败；2、token expires：token过期；3、verify aksk signature fail：AK/SK认证失败。 | 1、token解析失败，请检查获取token的方法，请求体信息是否填写正确，token是否正确；检查获取token的环境与调用的环境是否一致。
 2、token超时，请重新获取token，使用不过期的token。
（3）请检查AK/SK是否正确（AK对应的SK错误，不匹配；AK/SK中多填了空格）。
（4）AK/SK频繁出现鉴权出错，连续错误5次以上，被锁定5分钟（5分钟内，则一直认为其是异常的鉴权请求），5分钟后解锁重新认证。
（5）检查帐号权限，是否欠费，被冻结等。
(6)检查请求header参数X-Auth-Token是否拼写正确。 |
| ModelArts.4101 |  | Token为空 | 发送的HTTP请求header中没有带x-auth-token的token请求认证信息，请检查发送的请求。 |
| ModelArts.4102 |  | 上云服务代理token中没有te_agency角色 | 发送的HTTP请求header中x-auth-token的token请求认证信息错误，请检查发送的请求和token。 |
| ModelArts.4103 |  | Token不合法 | 发送的HTTP请求header中x-auth-token的token请求认证信息错误，请检查发送的请求和token。 |
| ModelArts.4203 |  | 没有权限访问 | 请检查访问权限。 |
| APIG.0101 |  | 访问的API不存在或尚未在环境中发布。 | 1、采用本地API Explore调用方式，可以比对控制台下开通服务所对应的区域（控制台左上角）与API Explore实际调用区域（*Region）是否一致。
2、采用HTTP请求方法（POST，GET等）请检查URL是否拼写正确，例如，URL中是否缺少project_id，URI中的区域信息是否和调用服务配置的终端节点是否对应，具体终端节点的信息请参见[终端节点](https://support.huaweicloud.com/api-ocr/ocr_03_0062.html)。
3.具体的URI信息请在各接口的[API](https://support.huaweicloud.com/api-ocr/ocr_03_0014.html)页面中URL下查看。 |
| ModelArts.4504 |  | 子服务API不存在 | 请联系华为云支持人员。 |
| ModelArts.4104 |  | 请求body体长度不合法 | 请检查请求body体长度，要求Base64编码后大小不超过10MB。 |
| APIG.0308 |  | 发送请求超过了服务的默认配置限流 | 请参考[APIG.0308报错处理方法](https://support.huaweicloud.com/ocr_faq/ocr_01_0041.html)解决。 |
| ModelArts.4401 |  | 最大并发错误 | 请联系华为云支持人员。 |
| AIS.0105 |  | 算法计算失败 | 请联系华为云支持人员。 |
| AIS.0117 |  | 输入ID不存在 | 请检查入参中的classifier_id或template_id是否存在。 |
| AIS.0118 |  | 税局机关接口超时未响应，导致服务请求错误。 | 请等待税局机关接口恢复。 |
| AIS.0119 |  | 输入图片与模板匹配失败 | 请检查模板中的参照字段是否与输入图片匹配。 |
| AIS.0120 |  | 输入图片分类失败 | 请检查分类器中模板是否与输入图片匹配。 |
| AIS.0121 |  | 模板未配置识别区 | 请检查模板是否配置了识别区。 |
| AIS.0122 |  | 图片中存在两张及以上同面身份证 | 请检查图片中是否存在两张及以上同面身份证。身份证服务参数side为double_side时，图片中不能存在两张及以上同面身份证。 |
| ModelArts.4107 |  | 获取用户临时AK，SK异常 | 请联系华为云支持人员。 |
| ModelArts.4301 |  | 获取服务管理员token失败 | 请联系华为云支持人员。 |
| ModelArts.4302 |  | 访问服务失败 | 请联系华为云支持人员。 |
| ModelArts.4502 |  | 服务响应失败 | 请联系华为云支持人员。 |
| ModelArts.4503 |  | 服务不存在 | 请联系华为云支持人员。 |
| ModelArts.4505 |  | 服务内部错误 | 请联系华为云支持人员。 |
| ModelArts.4403 |  | 服务不可用 | 请联系华为云支持人员。 |
| APIG.0201 |  | 请求超时。 | 请参考[APIG.0201报错处理方法](https://support.huaweicloud.com/ocr_faq/ocr_01_0065.html)解决。 |
| ModelArts.4402 |  | 服务处理超时 | 请联系华为云支持人员。 |

