import { GenerativeModel, GoogleGenerativeAI, Part } from '@google/generative-ai';
import * as fs from 'fs';
import { json } from 'zod';
const GEMINI_API_KEY = "AIzaSyB_YKGXMJI-v-Th_4P2ZDwr7pfSf4PM6nc"
const MODEL = 'gemini-pro-vision';
export default class OCRFunctions {
    private readonly genAi: GoogleGenerativeAI
    private readonly model: GenerativeModel
    constructor() {
        this.genAi = new GoogleGenerativeAI(GEMINI_API_KEY)
        this.model = this.genAi.getGenerativeModel({ model: MODEL })
    }
    private fileToGenerativePart(path: string, mimeType: string): Part {
        return {
            inlineData: {
                data: Buffer.from(fs.readFileSync(path)).toString("base64"),
                mimeType
            },
        };
    }



    public async getOCR(imageFilePath: string): Promise<Map<String, any> | null> {
        const prompt = `
    Analyze the following receipt image. Extract the store name, the total price, 
    and a list of all items with their individual prices, currency code in three letters like INR,
    
    Provide the output ONLY as a valid JSON object. Do not include any other text, comments, or explanations.
    
    Use this JSON schema:
    {
      "category": "string",
      "totalPrice": "number",
      "items": [
        { "name": "string", "price": "number" }
      ]
      "currency_code": "string",
    }`;
        const imagePart = this.fileToGenerativePart(imageFilePath, "image/jpeg")
        const textPart = { text: prompt };
        try {
            console.log('Sending request to Gemini...');
            const result = await this.model.generateContent([textPart, imagePart]);
            const response = result.response;

            // 5. Extract and parse the JSON response
            const rawJson = response.text();
            if (!rawJson) {
                console.error('⚠️ Gemini returned an empty response.');
                return null;
            }

            console.log('✅ Received raw response from Gemini.');
            // Clean the response: Gemini sometimes wraps JSON in ```json ... ```
            const cleanedJson = rawJson.replace(/```json\n|```/g, '').trim();

            const parsedJSON = JSON.parse(cleanedJson);

            return parsedJSON;

        } catch (error) {
            console.error('❌ ERROR extracting data:', error);
            return null;
        }
    }
}



