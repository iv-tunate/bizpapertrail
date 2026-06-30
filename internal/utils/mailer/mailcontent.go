package mailer

import (
	"strings"
	"time"
)

func LoginMail(name, token string) string {
	content := `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Login Verification</title>
    <style>
        body {
            font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', 'Roboto', 'Oxygen', 'Ubuntu', 'Cantarell', 'Fira Sans', 'Droid Sans', 'Helvetica Neue', sans-serif;
            margin: 0;
            padding: 0;
            background-color: #f4f7fe;
        }
        .container {
            max-width: 600px;
            margin: 0 auto;
            background-color: #ffffff;
        }
        .header {
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
            padding: 40px 30px;
            text-align: center;
        }
        .header h1 {
            color: #ffffff;
            margin: 0;
            font-size: 28px;
            font-weight: 700;
        }
        .content {
            padding: 40px 30px;
            color: #333333;
            line-height: 1.6;
        }
        .verification-code {
            background-color: #f0f4ff;
            border-left: 4px solid #667eea;
            padding: 20px;
            margin: 20px 0;
            text-align: center;
        }
        .verification-code h2 {
            color: #333333;
            margin: 0 0 10px 0;
            font-size: 32px;
            font-weight: 700;
            letter-spacing: 4px;
        }
        .verification-code p {
            color: #666666;
            margin: 0;
            font-size: 14px;
        }
        .security-info {
            background-color: #f8f9fc;
            border-radius: 8px;
            padding: 20px;
            margin: 30px 0;
        }
        .security-info h3 {
            color: #666666;
            margin: 0 0 15px 0;
            font-size: 16px;
            font-weight: 700;
        }
        .security-info ul {
            margin: 0;
            padding-left: 20px;
            color: #666666;
        }
        .security-info li {
            margin-bottom: 10px;
            font-size: 14px;
        }
        .footer {
            background-color: #f8f9fc;
            padding: 30px;
            text-align: center;
            border-top: 1px solid #e0e0e0;
        }
        .footer p {
            color: #999999;
            margin: 0 0 10px 0;
            font-size: 14px;
        }
        .footer-links a {
            color: #667eea;
            text-decoration: none;
            margin: 0 10px;
            font-size: 12px;
        }
    </style>
</head>
<body>
    <div class="container">
        <!-- Header -->
        <div class="header">
            <h1>BizPaperTrail</h1>
        </div>

        <!-- Content -->
        <div class="content">
            <p>Hello ${name},</p>
            
            <p>A login attempt was made on your BizPaperTrail account. For your security, we've sent this One-Time Password (OTP). Please keep this code confidential.</p>

            <!-- Verification Code -->
            <div class="verification-code">
                <h2>${token}</h2>
                <p>Valid for 5 minutes</p>
            </div>

            <p>If you did not initiate this login, please disregard this email. No changes have been made to your account.</p>

            <!-- Security Information -->
            <div class="security-info">
                <h3>Security Tips</h3>
                <ul>
                    <li>Never share your login code with anyone</li>
                    <li>Do not forward this email</li>
                    <li>We will never ask for your password via email</li>
                </ul>
            </div>

            <p>Thank you for using BizPaperTrail.</p>
            
            <p>Best regards,</p>
            <p><strong>The BizPaperTrail Team</strong></p>
        </div>

        <!-- Footer -->
        <div class="footer">
            <p>&copy; ${CURDATE()} BizPaperTrail. All rights reserved.</p>
            <div class="footer-links">
                <a href="#">Privacy Policy</a>
                <a href="#">Terms of Service</a>
            </div>
        </div>
    </div>
</body>
</html>`

	content = strings.ReplaceAll(content, "${CURDATE()}", time.Now().Format("2006-01-02"))
	content = strings.ReplaceAll(content, "${name}", name)
	content = strings.ReplaceAll(content, "${token}", token)

	return content
}

func VerifyRegistrationMail(name, otp string) string {
	content := `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Verify Your Email Address</title>
    <style>
        body {
            font-family: 'Segoe UI', Tahoma, Geneva, Verdana, sans-serif;
            margin: 0;
            padding: 0;
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
            color: #333;
        }
        .container {
            max-width: 600px;
            margin: 20px auto;
            background: #fff;
            border-radius: 10px;
            overflow: hidden;
            box-shadow: 0 0 20px rgba(0, 0, 0, 0.1);
        }
        .header {
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
            padding: 40px;
            text-align: center;
        }
        .header h1 {
            color: #fff;
            margin: 0;
            font-size: 28px;
            font-weight: 700;
        }
        .content {
            padding: 40px;
            color: #333;
            line-height: 1.6;
        }
        .otp-box {
            background: #f8f9fa;
            border-left: 5px solid #667eea;
            padding: 25px;
            margin: 30px 0;
            text-align: center;
        }
        .otp-box h2 {
            color: #667eea;
            margin: 0 0 10px 0;
            font-size: 32px;
            font-weight: 700;
            letter-spacing: 4px;
        }
        .otp-box p {
            color: #666;
            margin: 0;
            font-size: 14px;
        }
        .info-box {
            background: #f8f9fa;
            padding: 20px;
            border-radius: 8px;
            margin: 30px 0;
        }
        .info-box h3 {
            color: #333;
            margin: 0 0 15px 0;
            font-size: 16px;
            font-weight: 700;
        }
        .info-box ul {
            margin: 0;
            padding-left: 20px;
            color: #666;
        }
        .info-box li {
            margin-bottom: 10px;
            font-size: 14px;
        }
        .footer {
            background: #f8f9fa;
            padding: 30px;
            text-align: center;
            border-top: 1px solid #eee;
        }
        .footer p {
            color: #999;
            margin: 0 0 10px 0;
            font-size: 14px;
        }
        .footer-links a {
            color: #667eea;
            text-decoration: none;
            margin: 0 10px;
            font-size: 12px;
        }
    </style>
</head>
<body>
    <div class="container">
        <!-- Header -->
        <div class="header">
            <h1>BizPaperTrail</h1>
        </div>

        <!-- Content -->
        <div class="content">
            <p>Hi ${name},</p>
            
            <p>Thank you for joining BizPaperTrail! We're excited to have you on board. To complete your registration, please use the verification code below.</p>

            <!-- Verification Code -->
            <div class="otp-box">
                <h2>${otp}</h2>
                <p>Your verification code</p>
                <p style="font-size: 12px; color: #999; margin-top: 10px;">This code will expire in 5 minutes</p>
            </div>

            <p>Enter this code in the verification field on our website to complete your registration.</p>

            <!-- Important Information -->
            <div class="info-box">
                <h3>Why do you need this code?</h3>
                <ul>
                    <li>To verify your email address</li>
                    <li>To protect your account from unauthorized access</li>
                    <li>To ensure secure account activation</li>
                </ul>
            </div>

            <p>If you did not create this account, please ignore this email.</p>
            
            <p>Best regards,</p>
            <p><strong>The BizPaperTrail Team</strong></p>
        </div>

        <!-- Footer -->
        <div class="footer">
            <p>&copy; ${CURDATE()} BizPaperTrail. All rights reserved.</p>
            <div class="footer-links">
                <a href="#">Privacy Policy</a>
                <a href="#">Terms of Service</a>
            </div>
        </div>
    </div>
</body>
</html>`

	content = strings.ReplaceAll(content, "${CURDATE()}", time.Now().Format("2006-01-02"))
	content = strings.ReplaceAll(content, "${name}", name)
	content = strings.ReplaceAll(content, "${otp}", otp)

	return content
}

func ResetPasswordMail(name, token string) string {
	content := `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Reset Your Password</title>
    <style>
        body {
            font-family: 'Segoe UI', Tahoma, Geneva, Verdana, sans-serif;
            margin: 0;
            padding: 0;
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
            color: #333;
        }
        .container {
            max-width: 600px;
            margin: 20px auto;
            background: #fff;
            border-radius: 10px;
            overflow: hidden;
            box-shadow: 0 0 20px rgba(0, 0, 0, 0.1);
        }
        .header {
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
            padding: 40px;
            text-align: center;
        }
        .header h1 {
            color: #fff;
            margin: 0;
            font-size: 28px;
            font-weight: 700;
        }
        .content {
            padding: 40px;
            color: #333;
            line-height: 1.6;
        }
        .token-box {
            background: #f8f9fa;
            border-left: 5px solid #667eea;
            padding: 25px;
            margin: 30px 0;
            text-align: center;
        }
        .token-box h2 {
            color: #667eea;
            margin: 0 0 10px 0;
            font-size: 32px;
            font-weight: 700;
            letter-spacing: 4px;
        }
        .token-box p {
            color: #666;
            margin: 0;
            font-size: 14px;
        }
        .info-box {
            background: #f8f9fa;
            padding: 20px;
            border-radius: 8px;
            margin: 30px 0;
        }
        .info-box h3 {
            color: #333;
            margin: 0 0 15px 0;
            font-size: 16px;
            font-weight: 700;
        }
        .info-box ul {
            margin: 0;
            padding-left: 20px;
            color: #666;
        }
        .info-box li {
            margin-bottom: 10px;
            font-size: 14px;
        }
        .footer {
            background: #f8f9fa;
            padding: 30px;
            text-align: center;
            border-top: 1px solid #eee;
        }
        .footer p {
            color: #999;
            margin: 0 0 10px 0;
            font-size: 14px;
        }
        .footer-links a {
            color: #667eea;
            text-decoration: none;
            margin: 0 10px;
            font-size: 12px;
        }
    </style>
</head>
<body>
    <div class="container">
        <!-- Header -->
        <div class="header">
            <h1>BizPaperTrail</h1>
        </div>

        <!-- Content -->
        <div class="content">
            <p>Hi ${name},</p>
            
            <p>We received a request to reset the password for your BizPaperTrail account. To proceed with the password reset, please use the verification code below.</p>

            <!-- Verification Code -->
            <div class="token-box">
                <h2>${token}</h2>
                <p>Your verification code</p>
                <p style="font-size: 12px; color: #999; margin-top: 10px;">This code will expire in 5 minutes</p>
            </div>

            <p>Enter this code in the verification field on our website to reset your password.</p>

            <!-- Important Information -->
            <div class="info-box">
                <h3>Security Tips</h3>
                <ul>
                    <li>Never share your password reset code with anyone</li>
                    <li>Do not forward this email</li>
                    <li>We will never ask for your password via email</li>
                </ul>
            </div>

            <p>If you did not request a password reset, please ignore this email. Your password will remain unchanged.</p>
            
            <p>Best regards,</p>
            <p><strong>The BizPaperTrail Team</strong></p>
        </div>

        <!-- Footer -->
        <div class="footer">
            <p>&copy; ${CURDATE()} BizPaperTrail. All rights reserved.</p>
            <div class="footer-links">
                <a href="#">Privacy Policy</a>
                <a href="#">Terms of Service</a>
            </div>
        </div>
    </div>
</body>
</html>`

	content = strings.ReplaceAll(content, "${CURDATE()}", time.Now().Format("2006-01-02"))
	content = strings.ReplaceAll(content, "${name}", name)
	content = strings.ReplaceAll(content, "${token}", token)

	return content
}

func InvoiceDueDateReminder(name, InvoiceNumber, duedate, amount, business_name, invoicelink string)string{
    content := `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>Invoice Due Date Reminder</title>
    <style>
        body {
            font-family: 'Segoe UI', Tahoma, Geneva, Verdana, sans-serif;
            margin: 0;
            padding: 0;
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
            color: #333;
        }
        .container {
            max-width: 600px;
            margin: 20px auto;
            background: #fff;
            border-radius: 10px;
            overflow: hidden;
            box-shadow: 0 0 20px rgba(0, 0, 0, 0.1);
        }
        .header {
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
            padding: 40px;
            text-align: center;
        }
        .header h1 {
            color: #fff;
            margin: 0;
            font-size: 28px;
            font-weight: 700;
        }
        .content {
            padding: 40px;
            color: #333;
            line-height: 1.6;
        }
        .token-box {
            background: #f8f9fa;
            border-left: 5px solid #667eea;
            padding: 25px;
            margin: 30px 0;
            text-align: center;
        }
        .token-box h2 {
            color: #667eea;
            margin: 0 0 10px 0;
            font-size: 32px;
            font-weight: 700;
            letter-spacing: 4px;
        }
        .token-box p {
            color: #666;
            margin: 0;
            font-size: 14px;
        }
        .info-box {
            background: #f8f9fa;
            padding: 20px;
            border-radius: 8px;
            margin: 30px 0;
        }
        .info-box h3 {
            color: #333;
            margin: 0 0 15px 0;
            font-size: 16px;
            font-weight: 700;
        }
        .info-box ul {
            margin: 0;
            padding-left: 20px;
            color: #666;
        }
        .info-box li {
            margin-bottom: 10px;
            font-size: 14px;
        }
        .footer {
            background: #f8f9fa;
            padding: 30px;
            text-align: center;
            border-top: 1px solid #eee;
        }
        .footer p {
            color: #999;
            margin: 0 0 10px 0;
            font-size: 14px;
        }
        .footer-links a {
            color: #667eea;
            text-decoration: none;
            margin: 0 10px;
            font-size: 12px;
        }
    </style>
</head>
<body>
    <div class="container">
        <!-- Header -->
        <div class="header">
            <h1>BizPaperTrail</h1>
        </div>

        <!-- Content -->
        <div class="content">
            <p>Hello ${name},</p>
            
            <p>This is a reminder that your invoice #${InvoiceNumber} from ${business_name} is/was due on ${duedate}.</p>

            <p>Please make the payment to complete the transaction.</p>

            <!-- Important Information -->
            <div class="info-box">
                <h3>Details</h3>
                <ul>
                    <li>Invoice Number: ${InvoiceNumber}</li>
                    <li>Business Name: ${business_name}</li>
                    <li>Due Date: ${duedate}</li>
                    <li>Amount: ${amount}</li>
                    <li>Invoice Link: <a href="${invoicelink}">${invoicelink}</a></li>
                </ul>
            </div>

            <p>Thank you for your prompt payment.</p>
            
            <p>Best regards,</p>
            <p><strong>The BizPaperTrail Team</strong></p>
        </div>

        <!-- Footer -->
        <div class="footer">
            <p>&copy; ${CURDATE()} BizPaperTrail. All rights reserved.</p>
            <div class="footer-links">
                <a href="#">Privacy Policy</a>
                <a href="#">Terms of Service</a>
            </div>
        </div>
    </div>
</body>
</html>`

content = strings.ReplaceAll(content, "${CURDATE()}", time.Now().Format("2006-01-02"))
	content = strings.ReplaceAll(content, "${name}", name)
	content = strings.ReplaceAll(content, "${InvoiceNumber}", InvoiceNumber)
	content = strings.ReplaceAll(content, "${duedate}", duedate)
    content = strings.ReplaceAll(content, "${amount}", amount)
    content = strings.ReplaceAll(content, "${business_name}", business_name)
    content = strings.ReplaceAll(content, "${invoicelink}", invoicelink)

	return content
}
