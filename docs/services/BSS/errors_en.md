# BSS (BSS) Error Codes

This file is the model error code table for all operations of the service BSS. The "Common Error Codes" section of each operation document references this file.

| Error Code | HTTP Status | Description | Solution |
| --- | --- | --- | --- |
| CBC.0000 |  | success | The interface is invoked successfully. |
| CBC.0100 |  | Failed to verify the input parameter. | Check the input parameters. |
| CBC.0101 |  | The parameter is invalid. | Check the input parameters. |
| CBC.0150 |  | Invalid operation. | Try again or contact customer service. |
| CBC.0151 |  | Access denied. | Check the authentication information. |
| CBC.0154 |  | The token is invalid or expired. | Check the authentication information. |
| CBC.0155 |  | The current request is not allowed. | Try again or contact customer service. |
| CBC.0250 |  | Connection request control triggered. | Please try again later. |
| CBC.0999 |  | Other errors. | Submit a trouble ticket or contact customer service. |
| CBC.30000010 |  | The operation cannot be performed because the order does not exist. | Check the order status or contact customer service. |
| CBC.30010001 |  | Auto-renewal not supported. Selected resources no longer available. | Check the resources or select another resources. |
| CBC.30010035 |  | resource deleted. | Verify the resource status or select another resource operation. |
| CBC.30010036 |  | Renewal is only supported for primary resources. | Select a primary resource to renew or select another resource to be renewed. |
| CBC.3002 |  | The resource is locked. | Verify the resource status or select another resource operation. |
| CBC.30050006 |  | Automatic order payment failed. | Manually pay or contact customer service. |
| CBC.3006 |  | The cloud service type is not supported. | Check the cloud service type or select another cloud service type. |
| CBC.3016 |  | Expired resources exist. | Verify the resource status or select another resource operation. |
| CBC.3106 |  | Payment cannot be performed because the order status has changed. | Check the order status. |
| CBC.3112 |  | The coupon or stored value card has been used. | Check the usage of coupons or stored value cards. |
| CBC.3124 |  | The resource has been unsubscribed from. | Verify the resource status or select another resource operation. |
| CBC.3128 |  | The resource does not have a renewal period or the renewal period has taken effect. The renewal period cannot be unsubscribed from. | Verify the resource status or select another resource operation. |
| CBC.3141 |  | The quota or capacity of the cloud service is insufficient, or the specifications of the cloud service change. | Check the cloud service quota or capacity usage and the cloud service specification change. |
| CBC.3144 |  | Operation not supported. There is an order in progress for this resource. | Verify the resource status or select another resource operation. |
| CBC.3155 |  | The enterprise project fund quota is insufficient/the project is unavailable. | Check the enterprise project status and project fund quota usage. |
| CBC.3162 |  | The fuel bag you purchased does not meet the payment conditions. | Please check the payment conditions of the purchased fuel bag. |
| CBC.3185 |  | All cloud services must be unsubscribed. | Check the type of the unsubscribed resource. |
| CBC.3638 |  | Bandwidth refueling packages cannot be renewed. | Check the renewal resource type. |
| CBC.3640 |  | Resources that have refueling packages cannot be unsubscribed from. | Check the type of the unsubscribed resource. |
| CBC.4001 |  | The template does not exist. | Check the template status or contact customer service. |
| CBC.4002 |  | Failed to generate the verification code. | Try again or contact customer service. |
| CBC.4003 |  | The verification code is successfully generated but fails to be sent. | Try again or contact customer service. |
| CBC.4005 |  | The mobile number is empty. | Check whether the mobile number is correct. |
| CBC.4006 |  | Failed to verify the mobile number. | Check whether the mobile number is correct. |
| CBC.4008 |  | The verification code is available, but it has expired. | Check the verification code status or try again. |
| CBC.4009 |  | There is a verification code, but the number of verification failures exceeds 3. | Check the verification code status or try again. |
| CBC.4015 |  | The number of verification code sending times has reached the upper limit. | Try again later or contact customer service. |
| CBC.50000020 |  | The coupon can only be allocated to the specified recipient. | Check whether the voucher is issued to the specified customer or contact customer service. |
| CBC.50000021 |  | The recipient specified for the quota is not a customer of the tier-2 reseller. | Check whether the specified customer is a sub-customer of the elite service provider associated with the partner or contact customer service. |
| CBC.5001 |  | You has not been a partner. | The account is not a partner. Please change the account or apply to become a Huawei partner user. |
| CBC.50010085 |  | Customer association not allowed. The account of this partner has been restricted. | Customer association not allowed. The account of this partner has been restricted. |
| CBC.50010086 |  | Customer association not allowed. This partner is a Huawei Cloud reseller, and the account of its associated distributor has been restricted. | Customer association not allowed. This partner is a Huawei Cloud reseller, and the account of its associated distributor has been restricted. |
| CBC.5002 |  | The partner's customer does not exist. | Your account has been associated with a partner account. Please cancel the association before performing this operation. |
| CBC.5003 |  | The balance is insufficient. | The available credit balance is insufficient. Recharge the BP account and try again.\nThe customer's balance is insufficient. Recharge the account or contact the partner to allocate funds. |
| CBC.5004 |  | You do not have the operation permission for the customer. | If the account is not a BP user, change the account or apply for association as a BP sub-user. |
| CBC.5005 |  | The customer is being certified by HUAWEI CLOUD. | Real-name authentication is in progress. Do not submit it again. |
| CBC.5006 |  | The customer type (individual/enterprise) is different from that of HUAWEI CLOUD storage. | An error occurs during real-name authentication. The user type may be incorrect. |
| CBC.5007 |  | The subscribed products must belong to the same region. | The subscribed products must belong to the same region. |
| CBC.5008 |  | The quota value exceeds the limit that can be set by the partner. | The quota exceeds the quota that can be set in the BP. |
| CBC.5009 |  | The partner does not have the permission to modify or query quotas. | BP does not have the permission to modify or query quotas. Apply for the quota interface permission from HUAWEI CLOUD. |
| CBC.5012 |  | The customer login name already exists. | The account already exists. |
| CBC.5014 |  | The customer mobile number already exists. | The user's mobile number already exists. |
| CBC.5015 |  | The format of the customer login name is invalid. | The account format is incorrect. Enter a correct account as prompted. |
| CBC.5017 |  | The format of the customer mobile number is invalid. | The format of the mobile number is incorrect. Enter the mobile number as prompted. |
| CBC.5018 |  | Duplicate xAccountId. | Duplicate sub-customer ID. Generate another sub-customer ID (machine-machine interface). |
| CBC.5019 |  | The number of customers exceeds the license limit. | The number of tenants exceeds the license limit. Apply for more domains. |
| CBC.5020 |  | Partial failure. | Partial failure (machine-machine interface) |
| CBC.5021 |  | In recommendation mode, account adjustment and recycling cannot be performed for customers. | Subcustomers cannot be adjusted or reclaimed in recommendation mode. Adjust the current mode. |
| CBC.5023 |  | The account type does not match the partner association type. | Check whether the account type matches the partner association type. |
| CBC.5024 |  | The association type of the customer cannot invoke this interface. | Check the customer association type or perform the operation with another customer. |
| CBC.5025 |  | An exception occurred when the customer authorizes the partner. | Try again later or contact customer service. |
| CBC.5037 |  | No invoiced amount. | Check the consumption of the customer that needs to be invoiced. |
| CBC.5041 |  | Resources in the order have been unsubscribed from. | Check the resource status in the order. |
| CBC.6001 |  | Required param resource id or riInstanceId is null or empty. | Check the resource id or riInstanceId. |
| CBC.6006 |  | The product for which you inquired could not be found. | Check whether the product to be queried exists or contact customer service. |
| CBC.7001 |  | The enterprise master account is not associated with the member account and cannot be allocated to the member account. | Check whether the enterprise master account is associated with member accounts. |
| CBC.7004 |  | The service operation does not meet service check requirements. | Check whether the operation meets the service check items or contact customer service. |
| CBC.70600026 |  | Huawei Cloud cannot review the information you submitted for real-name authentication. Contact your account manager. | Huawei Cloud cannot review the information you submitted for real-name authentication. Contact your account manager. |
| CBC.7151 |  | The verification code is invalid. | Check the verification code status. |
| CBC.7152 |  | The verification code is incorrect. | Verify that the verification code is correct. |
| CBC.7181 |  | The validity period of the credit line allocated or withdrawn has expired. | Check the validity period of the credit limit. |
| CBC.7188 |  | The customer has been authenticated by real-name or is being reviewed. | Check the customer's real-name authentication. |
| CBC.7189 |  | The number of customers using the certificate number for real-name authentication has exceeded the system limit. | Check the real-name authentication usage of the certificate number or contact customer service. |
| CBC.7191 |  | The number of real-name authentication attempts exceeds the upper limit. | Check the maximum number of real-name authentication attempts or contact customer service. |
| CBC.7193 |  | The certificate number is a violation certificate number and cannot be authenticated by real name. | Check the ID number status or contact customer service. |
| CBC.7202 |  | Real-name authentication fails. | Try again or contact customer service. |
| CBC.7209 |  | The number of registered mobile numbers exceeds the upper limit. | Contact customer service to adjust the maximum number of registered mobile numbers. |
| CBC.7219 |  | The real-name authentication information does not match the face. | Try again or contact customer service. |
| CBC.7228 |  | Invalid customer password format. | Check the password format or contact customer service. |
| CBC.7253 |  | Invalid or ambiguous certificate photo. | Check the photo status or upload the photo again. |
| CBC.7255 |  | The cardholder's identity information or mobile number is incorrect. | Check the cardholder's identity and mobile number. |
| CBC.7256 |  | The legal entity information is incorrect. | Check the legal entity information or contact customer service. |
| CBC.7257 |  | The enterprise information is incorrect. | Check whether the enterprise information is correct. |
| CBC.7258 |  | The card status is incorrect (possibly a blocked or expired card). | Check your bank card status or use another bank card. |
| CBC.7259 |  | Authentication payment is not enabled for the bank card. (If you use Bank of Communications, Beijing Bank, Bank of Shanghai, Guangfa Bank, Shanghai Pudong Development Bank or Ping An Bank bank cards for personal real-name authentication, you need to open UnionPay online payment with this bank card first). | Check whether authentication is enabled for the bank card. |
| CBC.7260 |  | Failed to call UnionPay and the issuing bank. Please try again later or use another bank card. | Please try again later or use a different bank card. |
| CBC.7261 |  | This bank card is not supported. Please try another bank card. | Please try a different bank card. |
| CBC.7262 |  | The banking system or network is abnormal. | Please try again later or use a different bank card. |
| CBC.7265 |  | You are a partner and cannot be authenticated as an individual. | Use personal identification information for real-name authentication. |
| CBC.7267 |  | Re-authentication is not allowed because the enterprise member account is being associated. | Check the association status of the enterprise member account and use another enterprise member account for real-name authentication or contact customer service. |
| CBC.8003 |  | The bill cycle or order in which the customer has negative consumption is not included in the bill cycle or order set. | Check the customer's consumption and whether the order is included in the billing bill cycle or order set. |
| CBC.8005 |  | The data in the consumption subtable is empty. | Check the customer's consumption data. |
| CBC.8006 |  | Failed to obtain the subscriber's subscription entity. | Try again later or contact customer service. |
| CBC.8007 |  | Billing by bill cycle is not supported in the Marketplace. | Check the billing information. The Marketplace does not support billing by bill cycle. |
| CBC.8008 |  | Invoicing by order, there are multiple identical orders (reserved) in the request. | Invoicing by order, there are multiple identical orders (reserved) in the request. |
| CBC.8009 |  | Invoicing by bill cycle. The request contains multiple identical bill cycles. | Check the billing information. The request contains multiple identical bill cycles. |
| CBC.8012 |  | Invoice notes or business registration address contains characters that gbk cannot resolve. | Check the invoice remarks or enterprise registration address. |
| CBC.8016 |  | The invoiced amount of e-tickets cannot exceed 1,000,000. | Check whether the invoice amount of the e-ticket exceeds 1 million. |
| CBC.8202 |  | e-invoice cannot be issued because the invoice cloud is not interconnected. | e-invoice cannot be issued because the invoice cloud is not interconnected. |
| CBC.8203 |  | E-invoices cannot be issued for VAT special invoices. | E-invoices cannot be issued for VAT special invoices. |
| CBC.8207 |  | The invoiced amount is incorrect. | Check whether the invoice amount is correct. |
| CBC.8209 |  | Invoicing by bill cycle, the bill cycle list is empty or the number of bill cycles exceeds the maximum. | Check whether the bill cycle list is empty or the number of bill cycles exceeds the maximum. |
| CBC.8210 |  | The invoiced amount cannot be greater than the actual invoiced amount. | Check whether the invoice amount is correct. |
| CBC.8211 |  | The invoiced amount is less than the minimum invoiceable amount. | Check whether the invoice amount is correct. |
| CBC.8214 |  | The user account has been frozen. | Check the user account status. |
| CBC.8215 |  | The real-name authentication fails. | Try again later or contact customer service. |
| CBC.8216 |  | Special invoices cannot be issued for individual invoices. | Special invoices cannot be issued for individual invoices. |
| CBC.8217 |  | Taxpayer Identification Number or Uniform Social Credit Code verification failed. | Check the Taxpayer Identification Number or Uniform Social Credit Code. |
| CBC.8218 |  | Invoicing by order, the order list is empty or the number of orders exceeds the maximum (reserved). | Invoicing by order, the order list is empty or the number of orders exceeds the maximum (reserved). |
| CBC.8224 |  | HUAWEI CLOUD billing for postpaid users does not support billing by order. | HUAWEI CLOUD billing for postpaid users does not support billing by order. |
| CBC.8225 |  | Billing based on receipt can only be initiated from CBC (reserved). | Billing based on receipt can only be initiated from CBC (reserved). |
| CBC.8231 |  | The outstanding amount is incorrect. | Check the outstanding amount. |
| CBC.8232 |  | E-invoices cannot be issued with VAT regular invoices. | E-invoices cannot be issued with VAT regular invoices. |
| CBC.99000000 |  | You do not have the operation permission for the customer. | Check the relationship between the partner and the customer. |
| CBC.99000004 |  | An exception occurred when the customer authorizes the partner. | Try again later or contact customer service. |
| CBC.99000006 |  | The record ID to be queried or updated does not exist. | Check the status of the queried or updated record, or perform the operation with another record. |
| CBC.99000011 |  | Failed to set the discount. | Check whether the discount setting is correct or contact customer service. |
| CBC.99000012 |  | The quota does not exist or the quota status is incorrect. | Check the quota status or contact customer service. |
| CBC.99000013 |  | The coupon amount is insufficient. | Check the coupon amount. |
| CBC.99000014 |  | The coupon cannot be issued to customers of this cooperation type. | Check the cooperation type of the customer. |
| CBC.99000015 |  | Issue coupons failed. The status of the quota does not support coupon allocation. | Issue coupons failed. The status of the quota does not support coupon allocation. |
| CBC.99000016 |  | The sub-customer does not exist or is not a sub-customer of the partner. | Check the sub-customer status or the relationship between the partner and the customer. |
| CBC.99000017 |  | The quota has not taken effect or has expired. | Check the quota status. |
| CBC.99000018 |  | The face value of the coupon must not be less than the minimum value. | Check the face value of the coupon. |
| CBC.99000019 |  | The face value of the coupon cannot be greater than the maximum value. | Check the face value of the coupon. |
| CBC.99000020 |  | The number of coupons exceeds the maximum. | Please check the limit on the number of coupons. |
| CBC.99000021 |  | The total face value of the coupon cannot exceed the total face value. | Check the total face value of the coupon. |
| CBC.99000022 |  | The coupon can be issued only to the first associated child customer. | The coupon can be issued only to the first associated child customer. |
| CBC.99000023 |  | The cloud service limit and product limit of the coupon exceed the limit. | The cloud service limit and product limit of the coupon exceed the limit. |
| CBC.99000024 |  | The coupon usage restriction (subscription type list) is not within the limit. | The coupon usage restriction (subscription type list) is not within the limit. |
| CBC.99000025 |  | Partners of this type cannot issue coupons to themselves. | Partners of this type cannot issue coupons to themselves. |
| CBC.99000026 |  | The verification code is incorrect. | Verify that the verification code is correct. |
| CBC.99000027 |  | The verification code has expired. | Check the verification code status. |
| CBC.99000029 |  | The mobile number already exists. | Check whether the entered mobile number already exists. |
| CBC.99000030 |  | The mobile number exceeds the limit. | Check whether the mobile number exceeds the upper limit. |
| CBC.99000031 |  | DomainName Invalid. | Check whether domainName is valid. |
| CBC.99000034 |  | Currently, customers in this country cannot register with HUAWEI CLOUD. | Currently, customers in this country cannot register with HUAWEI CLOUD. |
| CBC.99000035 |  | This customer has not been associated with you. | Check the association between the partner and the sub-customer. |
| CBC.99000036 |  | Invalid customer password format. | Check whether the password format is correct. |
| CBC.99000037 |  | You do not have the permission to operate this elite service provider. | Check the association between tier-1 resellers and elite service providers. |
| CBC.99000038 |  | The customer login name already exists. | Check whether the customer login name already exists. |
| CBC.99000041 |  | Only unified discounts can be queried. | Check the discount type. |
| CBC.99000043 |  | The enterprise master account fails to allocate or reclaim resources from the enterprise member account. | The enterprise master account fails to allocate or reclaim resources from the enterprise member account. |
| CBC.99000045 |  | Vouchers sent to recommended sub-customers cannot be reclaimed. | Vouchers sent to recommended sub-customers cannot be reclaimed. |
| CBC.99000046 |  | Insufficient budget. | Please check the budget. |
| CBC.99000047 |  | The sub-customer allocation account for the recoverable amount does not exist. | Check the sub-customer allocation account status for the recoverable amount. |
| CBC.99000048 |  | The coupon has expired or has been reclaimed. | Please check the status of the voucher. |
| CBC.99000049 |  | The resale subcustomer has no account balance. | The resale sub-customer has no account balance. |
| CBC.99000050 |  | Querying the association result of the partner and sub-customer timed out. Query the customer list to confirm the association result. | Query the customer list to confirm the final association result. |
| CBC.99000051 |  | Customer creation failed because this mobile number or email address has been preregistered by Huawei. | Please register with the partner platform and try again. |
| CBC.99003004 |  | The resource depends on the resource. | Check the resource status and dependency. |
| CBC.99003012 |  | The resource ID does not exist. | Check the resource status. |
| CBC.99003016 |  | The resources have expired or do not exist. | Check the resource status. |
| CBC.99003100 |  | The current operation cannot be performed because some resources are in your pending orders. | Check the status of the order associated with the resource. |
| CBC.99003106 |  | Payment cannot be performed because the order status has changed. | Check the order status. |
| CBC.99003108 |  | The discount you selected is not available. | Check whether the discount is available. |
| CBC.99003110 |  | The order has passed the payment deadline. Please resubmit the order. | Please resubmit the order. |
| CBC.99003112 |  | The coupon or stored value card has been used. | Check the usage of coupons or stored value cards. |
| CBC.99003115 |  | An error occurred. Try again later. | Please try again later. |
| CBC.99003116 |  | The selected coupon limit cannot be used together with the discount. | The selected coupon limit cannot be used together with the discount. |
| CBC.99003117 |  | The minimum discount percentage is configured for the selected coupon, but the selected discount is smaller than the discount percentage. For example, if the minimum discount rate configured for a coupon is 90% and the selected discount is less than 90% in all order lines, the discount cannot be used. | The selected coupon is configured with a minimum discount rate, but the selected discount rate is smaller than the discount rate. Please select another one. |
| CBC.99003124 |  | The resource has been unsubscribed from. | Check the resource status. |
| CBC.99003128 |  | The resource does not have a renewal period or the renewal period has taken effect. The renewal period cannot be unsubscribed from. | Check the resource renewal period. |
| CBC.99003141 |  | The quota or capacity of the cloud service is insufficient, or the specifications of the cloud service change. | Check the cloud service quota or capacity usage and the cloud service specification change. |
| CBC.99003144 |  | Operation not supported. There is an order in progress for this resource. | Check the resource status. |
| CBC.99003151 |  | The discount you have selected cannot be used with other discounts. | The discount you have selected cannot be used with other discounts. |
| CBC.99003155 |  | The enterprise project fund quota is insufficient/the project is unavailable. | Check the enterprise project status and project fund quota usage. |
| CBC.99003156 |  | Coupons applicable to Marketplace products cannot be used together with dedicated coupons. | Check the coupon usage or change the coupon payment. |
| CBC.99003162 |  | The payment time must be earlier than the specified effective time. | Please check the payment conditions of the purchased fuel bag. |
| CBC.99003185 |  | All cloud services must be unsubscribed. | Check the type of the unsubscribed resource. |
| CBC.99003602 |  | Automatic renewal is not supported for expired or frozen resources. | Select another resource to be renewed. |
| CBC.99003605 |  | The automatic renewal has been canceled. The current operation cannot be performed. | Select another resource to renew. |
| CBC.99003608 |  | Select products cannot be changed to on-demand. | Check the product type. Select products cannot be changed to on-demand. |
| CBC.99003609 |  | The product type cannot be changed to pay-per-use. | Check the product type. |
| CBC.99003610 |  | Resources in the retention period cannot be converted to pay-per-use resources. | Resources in the retention period cannot be converted to pay-per-use resources. |
| CBC.99003611 |  | The pay-per-usage package cannot be set to on-demand. | The pay-per-usage package cannot be set to on-demand. |
| CBC.99003622 |  | Solution products cannot be changed to on-demand. | Solution products cannot be changed to on-demand. |
| CBC.99003623 |  | Other transactions that are being processed cannot be transferred to pay-per-use. | Other transactions that are being processed cannot be transferred to pay-per-use. |
| CBC.99003624 |  | Non-compliant frozen resources cannot be changed to on-demand. | Non-compliant frozen resources cannot be changed to on-demand. |
| CBC.99003625 |  | Freeze resources cannot be set to on-demand. | Freeze resources cannot be set to on-demand. |
| CBC.99003626 |  | The account has been frozen and cannot be changed to on-demand. | The account has been frozen and cannot be changed to on-demand. |
| CBC.99003634 |  | The resources that participate in the preferential package activity must be renewed as a whole and cannot be renewed together with other resources. | The resources that participate in the preferential package activity must be renewed as a whole and cannot be renewed together with other resources. |
| CBC.99003645 |  | Unsubscription not supported for the service type of the resource. | Unsubscription not supported for the service type of the resource. |
| CBC.99003638 |  | Bandwidth refueling package resources cannot be renewed. | Bandwidth refueling package resources cannot be renewed. |
| CBC.99003652 |  | The soft cloud package cannot be unsubscribed from. | The soft cloud package cannot be unsubscribed from. |
| CBC.99003654 |  | This renewal period cannot be canceled because it includes an add-on bandwidth package. | This renewal period cannot be canceled because it includes an add-on bandwidth package. |
| CBC.99004001 |  | The template does not exist. | Check the template status or contact customer service. |
| CBC.99004002 |  | Failed to generate the verification code. | Try again later or contact customer service. |
| CBC.99004003 |  | The verification code is successfully generated but fails to be sent. | Try again or contact customer service. |
| CBC.99004004 |  | The email address is empty or in an invalid format. | Check whether the email address is empty or in a valid format. |
| CBC.99004005 |  | The mobile number is empty or in invalid format. | Check whether the entered mobile number is empty or in a valid format. |
| CBC.99004006 |  | Failed to verify the mobile number. | Check whether the entered mobile number is correct. |
| CBC.99004008 |  | The verification code is available, but it has expired. | Check the verification code status. |
| CBC.99004009 |  | There is a verification code, but the number of verification failures exceeds 3. | Check the verification code status. |
| CBC.99004010 |  | The verification code entered by the client is incorrect. | Verify that the verification code is correct. |
| CBC.99004015 |  | The number of verification code sending times has reached the upper limit (15 times/hour, 60 times/day). | Try again later or contact customer service. |
| CBC.99005001 |  | Non-partners. | The account is not a partner. Please change the account or apply to become a Huawei partner user. |
| CBC.99005003 |  | The balance is insufficient. | The available credit balance is insufficient. Recharge the BP account and try again.\nThe customer's balance is insufficient. Recharge the account or contact the partner to allocate funds. |
| CBC.99005010 |  | The order cannot be canceled. | Check the order status. |
| CBC.99005026 |  | The order is not a configuration reduction or unsubscription order. | Check the order status or use another order. |
| CBC.99005030 |  | The attachment upload configuration for real-name authentication is not enabled for the partner. | Check whether the real-name authentication attachment upload function is enabled for the partner or contact customer service. |
| CBC.99005035 |  | Test partner accounts cannot use this interface. | The test partner account cannot use this interface. Change the account and try again. |
| CBC.99005036 |  | The customer does not support interface payment. | Contact customer service or use other payment methods. |
| CBC.99006006 |  | Product not found. | Check the product status or contact customer service. |
| CBC.99006055 |  | The price inquiry result exceeds the maximum amount. | The price inquiry result exceeds the upper limit. Change another product or specification and try again. |
| CBC.99006074 |  | The charging factor does not exist. | Check whether the charging factor exists. |
| CBC.99007000 |  | The customer does not exist. | Check the customer status. |
| CBC.99007004 |  | The service operation does not meet service check requirements. | Check whether the operation meets the service check items or contact customer service. |
| CBC.99007009 |  | 交易事务ID重复。 | Check whether the transaction ID exists or try again with another transaction ID. |
| CBC.99007181 |  | The validity period of the credit line allocated or withdrawn has expired. | Check the validity period of the credit limit. |
| CBC.99007188 |  | Real-name authentication fails. | Try again or contact customer service. |
| CBC.99007189 |  | The number of customers using the certificate number for real-name authentication has exceeded the system limit. | Check the real-name authentication usage of the certificate number or contact customer service. |
| CBC.99007191 |  | The number of real-name authentication attempts exceeds the upper limit. | Check the maximum number of real-name authentication attempts or contact customer service. |
| CBC.99007193 |  | The certificate number is a violation certificate number and cannot be authenticated by real name. | Check the ID number status or contact customer service. |
| CBC.99007197 |  | Your IP address has been restricted. | Try again later or contact customer service. |
| CBC.99007202 |  | The cardholder's identity information or mobile number is incorrect. | Check the cardholder's identity and mobile number. |
| CBC.99007219 |  | The card status is incorrect (possibly a blocked or expired card). | Check your bank card status or use another bank card. |
| CBC.99007253 |  | Invalid or ambiguous certificate photo. | Check the photo status or upload the photo again. |
| CBC.99007255 |  | The cardholder's identity information or mobile number is incorrect. | Check the cardholder's identity and mobile number. |
| CBC.99007256 |  | The legal entity information is incorrect. | Check the legal entity information or contact customer service. |
| CBC.99007257 |  | The enterprise information is incorrect. | Check whether the enterprise information is correct. |
| CBC.99007258 |  | The card status is incorrect (possibly a blocked or expired card). | Check your bank card status or use another bank card. |
| CBC.99007259 |  | Authentication payment is not enabled for the bank card. (If you use Bank of Communications, Beijing Bank, Bank of Shanghai, Guangfa Bank, Shanghai Pudong Development Bank or Ping An Bank bank cards for personal real-name authentication, you need to open UnionPay online payment with this bank card first). | Check whether authentication is enabled for the bank card. |
| CBC.99007260 |  | Failed to invoke the UnionPay interface with the card issuing bank. Try again later or use another bank card. | Please try again later or use a different bank card. |
| CBC.99007261 |  | This bank card is not supported. Please try another bank card. | Please try a different bank card. |
| CBC.99007262 |  | A network exception of the bank system occurs. | Please try again later or use a different bank card. |
| CBC.99007265 |  | You are a partner and cannot be authenticated as an individual. | Use personal identification information for real-name authentication. |
| CBC.99007267 |  | Re-authentication is not allowed because the enterprise member account is being associated. | Check the association status of the enterprise member account and use another enterprise member account for real-name authentication or contact customer service. |
| CBC.99007461 |  | You have unfinished allocation or withdrawal tasks. Please try again later. | Please try again later. |
| CBC.99006093 |  | Failed to obtain tax rate information. | Please try again later. |
| CBC.18000014 |  | Inactive Cost Management | Please active Cost Management |
| CBC.6055 |  | Calculate result exceeds max value. | Please change the query parameters and try again |
| CBC.99000039 |  | xAccountId exists. | Please change xaccountId |
| CBC.99003649 |  | Unsubscription not supported for cloud services in trial use. | Unsubscription not supported for cloud services in trial use. |
| CBC.99003656 |  | Unsubscription not supported for resources frozen due to security reasons. | Unsubscription not supported for resources frozen due to security reasons. |
| CBC.99003198 |  | Insufficient organization budget. | Insufficient organization budget. |
| CBC.99003631 |  | Unsubscribed, deleted, and released resources cannot be renewed. | Unsubscribed, deleted, and released resources cannot be renewed. |
| CBC.50000034 |  | Coupons cannot be issued to the enterprise member account. |  |
| CBC.30000052 |  | The resource or account has been already frozen. |  |
| CBC.99000082 |  | You have exceeded the maximum verification code requests allowed. |  |
| CBC.99003147 |  | Discounts and cash coupons cannot be used together. |  |
| CBC.99006073 |  | Project not found. |  |
| CBC.99008040 |  | Too many attempts. |  |
| CBC.99006066 |  | An error occurred during the query of the fee information. |  |
| CBC.99003650 |  | Unsubscription not supported for this cloud service from the KooGallery. |  |
| CBC.99006016 |  | Failed to query coupon information. |  |
| CBC.99006017 |  | Failed to query customer details. |  |
| CBC.99006024 |  | Failed to query product information. |  |
| CBC.99006050 |  | Incorrect usage measurement unit. |  |
| CBC.99007490 |  | You are not allowed to develop customers or create enterprise member accounts because you are now withdrawing from the Distribution Partner Program. |  |
| CBC.30050007 |  | It is not a primary resource, and the renewal quotation is not allowed. |  |
| CBC.30050008 |  | The period type or number of periods for the resource does not exist. |  |
| CBC.30050009 |  | The resources do not exist or has been deleted due to expiration. |  |
| CBC.30050010 |  | This operation is not allowed because some resources are included in the unpaid orders. |  |
| CBC.30050011 |  | The resources are being unsubscribed from or changed. |  |
| CBC.30050012 |  | Duplicate resource ID. |  |
| CBC.50010105 |  | Failed to allocate a coupon quota to the reseller who is withdrawing from the Distribution Partner Program. |  |
| CBC.30050013 |  | The product cannot be renewed. |  |
| CBC.0160 |  | This user is not allowed to perform this request. | This user is not allowed to perform this request. |
| CBC.99000086 |  | Ensure that you are associated with the member account for the independent accounting and your account has the same legal person with that of the member account. | Ensure that you are associated with the member account for the independent accounting and your account has the same legal person with that of the member account. |
| CBC.99000087 |  | An error occurred. Try again later. | An error occurred. Try again later. |
| CBC.99000088 |  | We have received your payment and it is currently being processed. Please do not attempt to make the payment again. | We have received your payment and it is currently being processed. Please do not attempt to make the payment again. |
| CBC.99003643 |  | Unsubscription not allowed for cloud services that have been invoiced. | Unsubscription not allowed for cloud services that have been invoiced. |
| CBC.50000010 |  | Coupon issuance not supported. Your coupon quota has been converted. | Coupon issuance not supported. Your coupon quota has been converted. |
| CBC.99003651 |  | Unsubscription not supported. An operation associated with this instance is in progress. | Unsubscription not supported. An operation associated with this instance is in progress. |
| CBC.99003154 |  | The sum of the existing and renewal durations has exceeded the maximum. Select another renewal duration. | The sum of the existing and renewal durations has exceeded the maximum. Select another renewal duration. |
| CBC.70900002 |  | You can only create an enterprise member account through the HIS platform. | You can only create an enterprise member account through the HIS platform. |
| CBC.70300008 |  | Only an enterprise master account can send SMS verification codes. | Only an enterprise master account can send SMS verification codes. |
| CBC.50000045 |  | No frequent operations are allowed for the same coupon quota. | No frequent operations are allowed for the same coupon quota. |
| CBC.99000092 |  | Incorrect subscription period. | Incorrect subscription period. |
| CBC.18000016 |  | Insufficient permissions. Contact your associated partner. | Insufficient permissions. Contact your associated partner. |
| CBC.99003647 |  | 该按需套餐包不支持退订。 | CBC.99003647 |
| CBC.99000089 |  | The current operation can only be performed on combined orders. | The current operation can only be performed on combined orders. |
| CBC.50010065 |  | Customer association not allowed. This partner is a Huawei Cloud reseller, and its associated distributor has already been disenrolled. | Customer association not allowed. This partner is a Huawei Cloud reseller, and its associated distributor has already been disenrolled. |
| CBC.50010059 |  | Customer association not supported for distributors. | Customer association not supported for distributors. |
| CBC.18000048 |  | Too many independent accounting members. Specify a member account for query. | Too many independent accounting members. Specify a member account for query. |
| CBC.99000084 |  | Querying account statements is not allowed for customers associated with a partner in the reseller model. | Querying account statements is not allowed for customers associated with a partner in the reseller model. |
| CBC.30010069 |  | The renewal period does not exist. | The renewal period does not exist. |
| CBC.30000067 |  | Unsubscription not supported. This resource has been deleted or the subscription to this resource has not been synchronized to CBC. | Unsubscription not supported. This resource has been deleted or the subscription to this resource has not been synchronized to CBC. |
| CBC.18000053 |  | Insufficient permissions. Contact your enterprise master. | Insufficient permissions. Contact your enterprise master. |
| CBC.50000054 |  | The product does not exist. | The product does not exist. |
| CBC.50000055 |  | The cloud service type does not exist. | The cloud service type does not exist. |
| CBC.0156 |  | Access denied. The customer does not belong to the website you are now at. | Access denied. The customer does not belong to the website you are now at. |
| CBC.99000099 |  | The certificate attachment the customer submitted for real-name authentication exceeded the maximum size allowed. | The certificate attachment the customer submitted for real-name authentication exceeded the maximum size allowed. |
| CBC.99000100 |  | Incorrect format of the certificate attachment the customer submitted for real-name authentication. | Incorrect format of the certificate attachment the customer submitted for real-name authentication. |
| CBC.99008056 |  | The maximum number of transactions allowed today has been reached. | The maximum number of transactions allowed today has been reached. |
| CBC.30000053 |  | Unsubscription not supported. The billing mode of the resource is Savings Plans. | Unsubscription not supported. The billing mode of the resource is Savings Plans. |
| CBC.70600032 |  | The operation has failed due to abnormal identity information, which could result in non-compliance risks. If you have any questions, please submit a service ticket to the customer service. | The operation has failed due to abnormal identity information, which could result in non-compliance risks. If you have any questions, please submit a service ticket to the customer service. |
| CBC.99007173 |  | The display name is the same as that of another member account. | The display name is the same as that of another member account. |
| CBC.99003143 |  | The product in this order is no longer available. | The product in this order is no longer available. |
| CBC.99003139 |  | Specifications of expired or frozen resources cannot be changed. Please renew the resources and try again. | Specifications of expired or frozen resources cannot be changed. Please renew the resources and try again. |
| CBC.99000062 |  | Cannot create multiple at the same time | Cannot create multiple at the same time |
| CBC.80021021 |  | The query time span cannot exceed one year. | The query time span cannot exceed one year. |
| CBC.30010097 |  | Unsupported renewal period for this product. | Unsupported renewal period for this product. |
| CBC.30010094 |  | Unsubscription not supported for this product. | Unsubscription not supported for this product. |
| CBC.30010096 |  | Orders of dedicated zone or Cloud Alliance cannot be directly operated at this site. | Orders of dedicated zone or Cloud Alliance cannot be directly operated at this site. |
| CBC.30010062 |  | Immediate change from yearly/monthly to pay-per-use is not supported for this product. | Immediate change from yearly/monthly to pay-per-use is not supported for this product. |
| CBC.30000077 |  | Some resources failed to switch to pay-per-use. Remove them and re-submit to proceed. | Some resources failed to switch to pay-per-use. Remove them and re-submit to proceed. |
| CBC.30000078 |  | Sub-resource IDs not allowed in requests for changing to pay-per-use. | Sub-resource IDs not allowed in requests for changing to pay-per-use. |
| CBC.30000079 |  | Switching to pay-per-use not supported. Request contains invalid resource IDs. | Switching to pay-per-use not supported. Request contains invalid resource IDs. |
| CBC.30010055 |  | Frozen resources cannot be changed to pay-per-use. | Frozen resources cannot be changed to pay-per-use. |
| CBC.30010056 |  | Expired instances cannot be changed to pay-per-use. | Expired instances cannot be changed to pay-per-use. |
| CBC.99000098 |  | Switching to pay-per-use not supported. Request already contains pay-per-use resources. | Switching to pay-per-use not supported. Request already contains pay-per-use resources. |
| CBC.99007297 |  | Use your Huawei Cloud account. | Operation not allowed for IAM users. |

