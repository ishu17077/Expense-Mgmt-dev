"use client";

import { useState } from "react";


export default function signINPage() {
  const [formData, setFormData] = useState({
    email: "",
    password: "",
  });
    const forgotpass = () => {
        // for email verification when user forget pass then genrate random pass and send it to email
    }

  const handleChange = (e: React.ChangeEvent<HTMLInputElement>) => {
    const { name, value } = e.target;
    setFormData((prev) => ({
      ...prev,
      [name]: value,
    }));
  };

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    console.log("SignIn data:", formData);
    // Reset form
    setFormData({
      email: "",
      password: "",
    });
  };

  return (
    <div className="h-screen bg-gradient-to-br from-[#a3ebb1] to-[#18a558] flex flex-col justify-center py-12 sm:px-6 lg:px-8">
      <div className="sm:mx-auto sm:w-full sm:max-w-md">
        <div className="bg-white py-8 px-6 shadow-2xl rounded-2xl">
          <div className="text-center mb-6">
            <h2 className="text-3xl font-bold text-[#116530]">Admin Sign In</h2>
            <p className="mt-2 text-sm text-gray-600">
              Access your company account
            </p>
          </div>

          <form className="space-y-5" onSubmit={handleSubmit}>
            {/* Email Field */}
            <div>
              <label
                htmlFor="email"
                className="block text-sm font-medium text-gray-700 mb-1"
              >
                Email
              </label>
              <div className="mt-1">
                <input
                  id="email"
                  name="email"
                  type="email"
                  autoComplete="email"
                  required
                  value={formData.email}
                  onChange={handleChange}
                  className="appearance-none block w-full px-4 py-3 border border-gray-300 rounded-lg shadow-sm placeholder-gray-400 focus:outline-none focus:ring-2 focus:ring-[#21b6a8] focus:border-[#21b6a8] sm:text-sm transition duration-200"
                  placeholder="Enter your email address"
                />
              </div>
            </div>

            {/* Password Field */}
            <div>
              <label
                htmlFor="password"
                className="block text-sm font-medium text-gray-700 mb-1"
              >
                Password
              </label>
              <div className="mt-1">
                <input
                  id="password"
                  name="password"
                  type="password"
                  autoComplete="current-password"
                  required
                  value={formData.password}
                  onChange={handleChange}
                  className="appearance-none block w-full px-4 py-3 border border-gray-300 rounded-lg shadow-sm placeholder-gray-400 focus:outline-none focus:ring-2 focus:ring-[#21b6a8] focus:border-[#21b6a8] sm:text-sm transition duration-200"
                  placeholder="Enter your password"
                />
              </div>
            </div>

            {/* SignIn Button */}
            <div className="pt-2">
              <button
                type="submit"
                className="w-full flex justify-center py-3 px-4 border border-transparent rounded-lg shadow-sm text-sm font-semibold text-white bg-[#116530] hover:bg-[#0d4f26] focus:outline-none focus:ring-2 focus:ring-offset-2 focus:ring-[#18a558] transition duration-200 transform hover:scale-[1.02]"
              >
                Sign In
              </button>
            </div>

            {/* Additional Options */}
            <div className="flex flex-col space-y-4 text-center">
              {/* Forgot Password */}
              <div>
                              <button
                                  onClick={forgotpass}
                  type="button"
                  className="text-sm text-[#116530] hover:text-[#0d4f26] font-medium transition duration-200"
                >
                  Forgot your password?
                </button>
              </div>

              {/* Divider */}
              <div className="relative">
                <div className="absolute inset-0 flex items-center">
                  <div className="w-full border-t border-gray-300"></div>
                </div>
                <div className="relative flex justify-center text-sm">
                  <span className="px-2 bg-white text-gray-500">Or</span>
                </div>
              </div>

              {/* Sign Up Option */}
              <div>
                <span className="text-sm text-gray-600">
                  Don't have an account?
                  <button
                    type="button"
                    className="font-medium text-[#21b6a8] hover:text-[#1a9287] transition duration-200"
                  >
                    Sign up
                  </button>
                </span>
              </div>
            </div>
          </form>
        </div>
      </div>
    </div>
  );
}
